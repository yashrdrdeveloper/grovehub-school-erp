package impl

import (
	"context"
	"time"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/identity/internal/app/entity"
	queries "grovehub/services/identity/internal/app/repository/passwordtoken/constants"
)

func (repository *Repository) Invalidate(ctx context.Context, accountID string, purpose entity.TokenPurpose) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}

	return coredatabase.TransactionDB(ctx, repository.db).
		Model(&entity.PasswordToken{}).
		Where(queries.Invalidate, accountID, purpose).
		Update("used_at", time.Now().UTC()).Error
}
