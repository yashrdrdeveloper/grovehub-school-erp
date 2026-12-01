package impl

import (
	"gorm.io/gorm"

	"grovehub/services/audit/internal/app/repository/storage"
)

type Repository struct {
	db *gorm.DB
}

var _ storage.Repository = (*Repository)(nil)

func New(db *gorm.DB) storage.Repository {
	return &Repository{db: db}
}
