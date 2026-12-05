package impl

import (
	"context"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation"
)

type Repository struct {
	db    *gorm.DB
	audit auditproducer.Producer
}

var _ invitationrepo.Repository = (*Repository)(nil)

func New(db *gorm.DB, audit auditproducer.Producer) invitationrepo.Repository {
	return &Repository{db: db, audit: audit}
}

func (repository *Repository) available(ctx context.Context) bool {
	return utils.IsNotNull(ctx) && utils.IsNotNull(repository) && utils.IsNotNull(repository.db)
}
