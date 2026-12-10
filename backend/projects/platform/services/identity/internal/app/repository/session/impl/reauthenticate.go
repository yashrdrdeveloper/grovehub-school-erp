package impl

import (
	"context"
	"time"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/identity/internal/app/entity"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	queries "grovehub/services/identity/internal/app/repository/session/constants/query"
)

func (repository *Repository) Reauthenticate(ctx context.Context, sessionID string, when time.Time) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}

	result := coredatabase.TransactionDB(ctx, repository.db).
		Model(&entity.Session{}).
		Where(queries.Reauthenticate, sessionID).
		Update(queries.ColumnReauthenticatedAt, when)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return sessionrepo.ErrInvalidSession
	}
	return nil
}
