package impl

import (
	"context"
	"time"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	queries "grovehub/services/identity/internal/app/repository/passwordtoken/constants"
)

func (repository *Repository) Consume(ctx context.Context, hash string, purpose entity.TokenPurpose, now time.Time) (string, error) {
	if !repository.available(ctx) {
		return "", coredatabase.ErrMissingDatabase
	}

	var result struct {
		AccountID string `gorm:"column:account_id"`
	}
	query := coredatabase.TransactionDB(ctx, repository.db).Raw(queries.Consume, now, hash, purpose, now).Scan(&result)
	if query.Error != nil {
		return "", query.Error
	}
	if utils.IsEmpty(result.AccountID) {
		return "", tokenrepo.ErrInvalidToken
	}
	return result.AccountID, nil
}
