package impl

import (
	"context"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation"
)

type Repository struct {
	db *gorm.DB
}

var _ invitationrepo.Repository = (*Repository)(nil)

func New(db *gorm.DB) invitationrepo.Repository {
	return &Repository{db: db}
}

func (repository *Repository) available(ctx context.Context) bool {
	return utils.IsNotNull(ctx) && utils.IsNotNull(repository) && utils.IsNotNull(repository.db)
}
