package impl

import (
	"context"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/account/constants"
)

type Repository struct {
	db *gorm.DB
}

var _ accountrepo.Repository = (*Repository)(nil)

func New(db *gorm.DB) accountrepo.Repository {
	return &Repository{db: db}
}

func (repository *Repository) dbFor(ctx context.Context) *gorm.DB {
	return coredatabase.TransactionDB(ctx, repository.db)
}

func (repository *Repository) projection(ctx context.Context) *gorm.DB {
	return repository.dbFor(ctx).Table("identity.accounts AS a").Select(constants.AccountProjection)
}
