package impl

import (
	"gorm.io/gorm"

	"grovehub/services/audit/internal/app/services/storage"
)

type Diagnostics struct {
	db *gorm.DB
}

var _ storage.Inspector = (*Diagnostics)(nil)

func New(db *gorm.DB) storage.Inspector {
	return &Diagnostics{db: db}
}
