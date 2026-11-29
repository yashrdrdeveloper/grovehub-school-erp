package impl

import (
	"gorm.io/gorm"

	auditclient "grovehub/services/audit/client/producer"
	integrationrepository "grovehub/services/integration/internal/app/repository/connection"
)

type ConnectionRepository struct {
	db    *gorm.DB
	audit auditclient.Client
}

var _ integrationrepository.ConnectionRepository = (*ConnectionRepository)(nil)

func NewConnectionRepository(db *gorm.DB, clients ...auditclient.Client) integrationrepository.ConnectionRepository {
	repository := &ConnectionRepository{db: db}
	if len(clients) > 0 {
		repository.audit = clients[0]
	}
	return repository
}
