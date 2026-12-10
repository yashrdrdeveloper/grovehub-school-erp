package impl

import (
	"context"
	"errors"
	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"
	"time"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/identity/internal/app/entity"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	queries "grovehub/services/identity/internal/app/repository/passwordtoken/constants/query"
)

func (repository *Repository) Inspect(ctx context.Context, hash string, purpose authenticationconstants.TokenPurpose, now time.Time) (entity.PasswordToken, error) {
	if !repository.available(ctx) {
		return entity.PasswordToken{}, coredatabase.ErrMissingDatabase
	}

	var token entity.PasswordToken
	err := coredatabase.TransactionDB(ctx, repository.db).
		Where(queries.Inspect, hash, purpose, now).
		Take(&token).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.PasswordToken{}, tokenrepo.ErrInvalidToken
	}
	return token, err
}
