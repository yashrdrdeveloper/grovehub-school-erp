// Package flows defines request-local state for connection creation.
package flows

import (
	"grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
)

type Create struct {
	TenantID   string
	Input      connection.CreateConnection
	Connection entity.Connection
}
