package impl

import (
	"gorm.io/gorm"

	"grovehub/services/audit/internal/app/repository/activity"
)

type Repository struct {
	db *gorm.DB
}

var _ activity.Storage = (*Repository)(nil)

func New(db *gorm.DB) activity.Storage {
	return &Repository{db: db}
}
