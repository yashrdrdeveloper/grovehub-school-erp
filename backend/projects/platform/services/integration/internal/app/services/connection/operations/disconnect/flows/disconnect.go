package flows

import "grovehub/services/integration/internal/app/entity"

type Disconnect struct {
	TenantID   string
	ID         string
	Connection entity.Connection
}
