package impl

import (
	"gorm.io/gorm"

	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
)

type Repository struct {
	db *gorm.DB
}

var _ tokenrepo.Repository = (*Repository)(nil)

func New(db *gorm.DB) tokenrepo.Repository {
	return &Repository{db: db}
}
