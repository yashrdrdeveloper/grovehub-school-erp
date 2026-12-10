package impl

import (
	"gorm.io/gorm"
	integrationrepository "grovehub/services/integration/internal/app/repository/connection"
)

type ConnectionRepository struct{ db *gorm.DB }

var _ integrationrepository.ConnectionRepository = (*ConnectionRepository)(nil)

func NewConnectionRepository(db *gorm.DB) integrationrepository.ConnectionRepository {
	return &ConnectionRepository{db: db}
}
