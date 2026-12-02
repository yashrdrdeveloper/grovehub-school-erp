package impl

import (
	"gorm.io/gorm"

	sessionrepo "grovehub/services/identity/internal/app/repository/session"
)

type Repository struct {
	db *gorm.DB
}

var _ sessionrepo.Repository = (*Repository)(nil)

func New(db *gorm.DB) sessionrepo.Repository {
	return &Repository{db: db}
}

var _ sessionrepo.AccessReader = (*Repository)(nil)

func NewAccessReader(db *gorm.DB) sessionrepo.AccessReader {
	return &Repository{db: db}
}
