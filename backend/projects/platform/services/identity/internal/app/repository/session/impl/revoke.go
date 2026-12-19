package impl

import (
	"context"
	"time"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/entity"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	queries "grovehub/services/identity/internal/app/repository/session/constants/query"
)

func (repository *Repository) Revoke(ctx context.Context, accountID string, sessionID string) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}

	query := coredatabase.TransactionDB(ctx, repository.db).
		Model(&entity.Session{}).
		Where(queries.Revoke, accountID, sessionID)
	if actor, ok := platformsession.PrincipalFrom(ctx); ok {
		if utils.IsNotEqual(actor.AccountID, accountID) {
			return sessionrepo.ErrInvalidSession
		}
		if utils.IsNotEmpty(actor.TenantID) || actor.SessionGeneration > 0 {
			query = query.Where(queries.RevokeGeneration, actor.TenantID, actor.SessionGeneration)
		}
	}
	result := query.Update(queries.ColumnRevokedAt, time.Now().UTC())
	if result.Error != nil {
		return result.Error
	}
	if utils.IsNotEqual(result.RowsAffected, 1) {
		return sessionrepo.ErrInvalidSession
	}
	return nil
}

func (repository *Repository) RevokeAll(ctx context.Context, accountID string) (int64, error) {
	if !repository.available(ctx) {
		return 0, coredatabase.ErrMissingDatabase
	}

	query := coredatabase.TransactionDB(ctx, repository.db).
		Model(&entity.Session{}).
		Where(queries.RevokeAll, accountID)
	if actor, ok := platformsession.PrincipalFrom(ctx); ok {
		if utils.IsNotEqual(actor.AccountID, accountID) {
			return 0, sessionrepo.ErrInvalidSession
		}
		if utils.IsNotEmpty(actor.TenantID) || actor.SessionGeneration > 0 {
			query = query.Where(queries.RevokeGeneration, actor.TenantID, actor.SessionGeneration)
		}
	}
	result := query.Update(queries.ColumnRevokedAt, time.Now().UTC())
	return result.RowsAffected, result.Error
}
