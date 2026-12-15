package flows

import (
	"grovehub/services/integration/internal/app/adapters/mail/contracts"
	"grovehub/services/integration/internal/app/entity"
)

type Begin struct {
	TenantID   string
	ID         string
	Connection entity.Connection
	Generation int64
	Strategy   contracts.OAuthStrategy
}
