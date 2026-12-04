package impl

import (
	"context"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
)

type Repository struct {
	db *gorm.DB
}

var _ tokenrepo.Repository = (*Repository)(nil)

func New(db *gorm.DB) tokenrepo.Repository {
	return &Repository{db: db}
}

func (repository *Repository) available(ctx context.Context) bool {
	return utils.IsNotNull(ctx) && utils.IsNotNull(repository) && utils.IsNotNull(repository.db)
}
