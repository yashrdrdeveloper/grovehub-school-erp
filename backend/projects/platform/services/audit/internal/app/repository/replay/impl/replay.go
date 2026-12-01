package impl

import (
	"gorm.io/gorm"

	"grovehub/services/audit/internal/app/repository/replay"
)

type Repository struct {
	db *gorm.DB
}

var _ replay.Repository = (*Repository)(nil)

func New(db *gorm.DB) replay.Repository {
	return &Repository{db: db}
}
