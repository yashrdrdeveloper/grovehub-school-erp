package flows

import (
	"encoding/json"

	"grovehub/services/integration/internal/app/entity"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
)

type Action struct {
	TenantID     string
	ConnectionID string
	Action       providerdto.Action
	Input        json.RawMessage
	DeliveryID   string
	Connection   entity.Connection
	Generation   int64
	Session      providerdto.Session
}

type SystemMail struct {
	TenantID   string
	Input      json.RawMessage
	DeliveryID string
}

type ConfigureSender struct {
	TenantID     string
	ConnectionID string
	Sender       entity.Connection
}
