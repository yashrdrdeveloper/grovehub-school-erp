package impl

import (
	"context"
	"time"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/identity/internal/app/entity"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	queries "grovehub/services/identity/internal/app/repository/session/constants/query"
)

func (repository *Repository) Rotate(ctx context.Context, session entity.Session, previousRefreshDigest string) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}

	query := coredatabase.TransactionDB(ctx, repository.db).
		Model(&entity.Session{}).
		Where(queries.Rotate, session.SessionID, previousRefreshDigest, time.Now().UTC())
	if session.TenantID == nil || *session.TenantID == "" {
		return sessionrepo.ErrInvalidSession
	}
	query = query.Where("tenant_id = ?", *session.TenantID)
	result := query.Updates(map[string]any{
		queries.ColumnAccessHash:      session.AccessHash,
		queries.ColumnRefreshHash:     session.RefreshHash,
		queries.ColumnAccessExpiresAt: session.AccessExpiresAt,
		queries.ColumnUpdatedAt:       session.UpdatedAt,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return sessionrepo.ErrInvalidSession
	}
	return nil
}
