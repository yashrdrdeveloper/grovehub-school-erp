package flows

import "grovehub/services/integration/internal/app/entity"

type List struct {
	TenantID    string
	OwnerGID    string
	Connections []entity.Connection
}
