package impl

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/foundation/internal/app/entity"
	repositoryerrors "grovehub/services/foundation/internal/app/repository/constants/errors"
	"grovehub/services/foundation/internal/app/repository/contact/constants/query"
	contacterrorshelpers "grovehub/services/foundation/internal/app/repository/contact/helpers/errors"
	queryhelpers "grovehub/services/foundation/internal/app/repository/contact/helpers/query"
	personquery "grovehub/services/foundation/internal/app/repository/person/constants/query"
)

// ReplaceForPerson replaces the Person-owned child collection atomically.
// It joins the outer PersonService transaction or creates its own transaction
// when called without one, so primary-reset, upsert, and deletion never partially commit.
func (repository *ContactRepository) ReplaceForPerson(ctx context.Context, gid string, contacts []entity.Contact) error {
	if utils.IsEmpty(gid) {
		return repositoryerrors.ErrContactOwnerMismatch
	}
	for _, contact := range contacts {
		if utils.IsNotEqual(contact.PersonGID, gid) {
			return repositoryerrors.ErrContactOwnerMismatch
		}
	}
	return coredatabase.RunTransaction(ctx, repository.db, func(txCtx context.Context) error {
		db := coredatabase.TransactionDB(txCtx, repository.db)
		// Lock the parent even for an empty collection. Independent replacements
		// for one aggregate must not interleave reset, upsert and delete.
		var owner entity.Person
		if err := db.Select(personquery.ColumnGID).Clauses(clause.Locking{Strength: query.LockUpdate}).
			Where(personquery.ByGID, gid).Take(&owner).Error; err != nil {
			return err
		}
		if err := db.Model(&entity.Contact{}).
			Where(query.ByPersonGID, gid).
			Update(query.ColumnIsPrimary, false).Error; err != nil {
			return err
		}
		if utils.IsNotEmpty(contacts) {
			if err := db.Clauses(clause.OnConflict{
				Columns: []clause.Column{
					{Name: query.ColumnPersonGID}, {Name: query.ColumnType}, {Name: query.ColumnNormalizedValue},
				},
				DoUpdates: clause.AssignmentColumns([]string{query.ColumnValue, query.ColumnIsPrimary, query.ColumnIsVerified, query.ColumnUpdatedAt}),
			}).Create(&contacts).Error; err != nil {
				return contacterrorshelpers.MapContactWriteError(err)
			}
		}
		return deleteStalePersonContacts(db, gid, contacts)
	})
}

func deleteStalePersonContacts(tx *gorm.DB, gid string, contacts []entity.Contact) error {
	stale := tx.Where(query.ByPersonGID, gid)
	if utils.IsEmpty(contacts) {
		return stale.Delete(&entity.Contact{}).Error
	}
	predicate, args := queryhelpers.ContactIdentityPredicate(contacts)
	return stale.Where(query.NotPrefix+predicate+query.PredicateSuffix, args...).Delete(&entity.Contact{}).Error
}
