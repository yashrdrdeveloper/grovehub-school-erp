package impl

import (
	"gorm.io/gorm"
	"grovehub/services/audit/internal/app/repository/projectactivity"
)

type Repository struct {
	db *gorm.DB
}

var _ projectactivity.Storage = (*Repository)(nil)

func New(db *gorm.DB) projectactivity.Storage {
	return &Repository{db: db}
}
