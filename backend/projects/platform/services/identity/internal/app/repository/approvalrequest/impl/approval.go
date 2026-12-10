package impl

import (
	"context"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/approvalrequest"
)

type Repository struct{ db *gorm.DB }

var _ approval.Repository = (*Repository)(nil)

func New(db *gorm.DB) approval.Repository { return &Repository{db: db} }

func (repository *Repository) dbFor(ctx context.Context) *gorm.DB {
	return coredatabase.TransactionDB(ctx, repository.db)
}

func (repository *Repository) available(ctx context.Context) bool {
	return utils.IsNotNull(ctx) && utils.IsNotNull(repository) && utils.IsNotNull(repository.db)
}
