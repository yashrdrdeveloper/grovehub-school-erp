package impl

import (
	"gorm.io/gorm"
	"grovehub/services/audit/internal/app/repository/rejectedevent"
)

type Repository struct {
	db *gorm.DB
}

var _ rejection.Storage = (*Repository)(nil)

func New(db *gorm.DB) rejection.Storage {
	return &Repository{db: db}
}
