package flows

import (
	"grovehub/services/integration/internal/app/entity"
	"grovehub/services/integration/internal/app/providers/mailprovider/contracts"
)

type Begin struct {
	TenantID   string
	ID         string
	Connection entity.Connection
	Generation int64
	Strategy   contracts.OAuthStrategy
}
