package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/identity/internal/app/entity"
)

func (repository *Repository) Issue(ctx context.Context, token entity.PasswordToken) error {
	return coredatabase.TransactionDB(ctx, repository.db).Create(&token).Error
}
