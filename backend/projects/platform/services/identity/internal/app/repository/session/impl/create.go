package impl

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/identity/internal/app/entity"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	queries "grovehub/services/identity/internal/app/repository/session/constants/query"
)

func (repository *Repository) Create(ctx context.Context, session entity.Session) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}

	return coredatabase.RunTransaction(ctx, repository.db, func(tx context.Context) error {
		if session.TenantID == nil || *session.TenantID == "" {
			return sessionrepo.ErrInvalidSession
		}
		db := coredatabase.TransactionDB(tx, repository.db)
		// Serialize session creation with account status changes. A login that
		// wins first is included in revocation; a later login sees inactive status.
		var account struct {
			Status domainconstants.AccountStatus
		}
		result := db.Raw(queries.LockAccountStatus, session.AccountID, *session.TenantID).Scan(&account)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 || account.Status != domainconstants.Active {
			return sessionrepo.ErrInvalidSession
		}
		return db.Create(&session).Error
	})
}
