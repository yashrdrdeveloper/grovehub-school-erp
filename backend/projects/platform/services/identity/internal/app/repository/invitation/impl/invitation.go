package impl

import (
	"gorm.io/gorm"

	auditclient "grovehub/services/audit/client/producer"
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation"
)

type Repository struct {
	db    *gorm.DB
	audit auditclient.Client
}

var _ invitationrepo.Repository = (*Repository)(nil)

func New(db *gorm.DB, audit auditclient.Client) invitationrepo.Repository {
	return &Repository{db: db, audit: audit}
}
