package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/foundation/internal/app/entity"
	"grovehub/services/foundation/internal/app/repository/contact/constants/query"
	queryhelpers "grovehub/services/foundation/internal/app/repository/contact/helpers/query"
)

func (repository *ContactRepository) FindByPersonGID(ctx context.Context, gid string) ([]entity.Contact, error) {
	contactsByGID, err := repository.FindByPersonGIDs(ctx, []string{gid})
	return contactsByGID[gid], err
}

func (repository *ContactRepository) FindByPersonGIDs(ctx context.Context, gids []string) (map[string][]entity.Contact, error) {
	contactsByGID := make(map[string][]entity.Contact, len(gids))
	if utils.IsEmpty(gids) {
		return contactsByGID, nil
	}
	contacts := make([]entity.Contact, 0)
	if err := coredatabase.TransactionDB(ctx, repository.db).
		Where(query.ByPersonGIDs, gids).
		Order(query.ContactOrder).
		Find(&contacts).Error; err != nil {
		return nil, err
	}
	for _, contact := range contacts {
		contactsByGID[contact.PersonGID] = append(contactsByGID[contact.PersonGID], contact)
	}
	return contactsByGID, nil
}

func (repository *ContactRepository) FindPersonGIDsByContacts(ctx context.Context, contacts []entity.Contact) ([]string, error) {
	if utils.IsEmpty(contacts) {
		return []string{}, nil
	}
	predicate, args := queryhelpers.ContactIdentityPredicate(contacts)
	gids := make([]string, 0)
	err := coredatabase.TransactionDB(ctx, repository.db).
		Model(&entity.Contact{}).
		Distinct(query.ColumnPersonGID).
		Where(predicate, args...).
		Order(query.ColumnPersonGID).
		Pluck(query.ColumnPersonGID, &gids).Error
	if err != nil {
		return nil, err
	}
	return gids, nil
}
