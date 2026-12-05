package impl

import (
	"gorm.io/gorm"

	infrastructure "grovehub/services/integration/internal/app/accessor/infrastructure"
	integrationrepository "grovehub/services/integration/internal/app/repository/connection"
)

type ConnectionRepository struct {
	db     *gorm.DB
	events infrastructure.EventStore
}

var _ integrationrepository.ConnectionRepository = (*ConnectionRepository)(nil)

func NewConnectionRepository(db *gorm.DB, stores ...infrastructure.EventStore) integrationrepository.ConnectionRepository {
	var store infrastructure.EventStore
	if len(stores) == 1 {
		store = stores[0]
	}
	return &ConnectionRepository{db: db, events: store}
}
