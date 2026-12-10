package impl

import (
	"context"
	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"
	"time"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	queries "grovehub/services/identity/internal/app/repository/passwordtoken/constants/query"
)

func (repository *Repository) Consume(ctx context.Context, hash string, purpose authenticationconstants.TokenPurpose, now time.Time) (string, error) {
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
