package impl

import (
	"gorm.io/gorm"

	contactrepository "grovehub/services/foundation/internal/app/repository/contact"
)

type ContactRepository struct {
	db *gorm.DB
}

func NewContactRepository(db *gorm.DB) contactrepository.ContactRepository {
	return &ContactRepository{db: db}
}

var _ contactrepository.ContactRepository = (*ContactRepository)(nil)
