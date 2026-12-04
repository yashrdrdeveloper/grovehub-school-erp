package impl

import (
	"context"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/role"
)

type Repository struct {
	db *gorm.DB
}

type detailRow struct {
	entity.Role `gorm:"embedded"`
	PersonaJSON string
}

var _ role.Repository = (*Repository)(nil)

func New(db *gorm.DB) role.Repository {
	return &Repository{db: db}
}

func (repository *Repository) available(ctx context.Context) bool {
	return utils.IsNotNull(ctx) && utils.IsNotNull(repository) && utils.IsNotNull(repository.db)
}
