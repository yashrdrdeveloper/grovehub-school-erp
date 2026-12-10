package impl

import (
	"gorm.io/gorm"
	"grovehub/services/audit/internal/app/repository/mutationreceipt"
)

type Repository struct {
	db *gorm.DB
}

var _ receipt.Storage = (*Repository)(nil)

func New(db *gorm.DB) receipt.Storage {
	return &Repository{db: db}
}
