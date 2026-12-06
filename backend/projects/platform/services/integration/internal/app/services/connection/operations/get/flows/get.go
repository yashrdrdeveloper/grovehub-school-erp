package flows

import "grovehub/services/integration/internal/app/entity"

type Get struct {
	TenantID   string
	ID         string
	Connection entity.Connection
}
