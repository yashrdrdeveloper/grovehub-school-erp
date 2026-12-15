package flows

import (
	"encoding/json"

	providerdto "grovehub/services/integration/internal/app/adapters/dto"
	"grovehub/services/integration/internal/app/entity"
)

type RunTest struct {
	TenantID   string
	ID         string
	Direction  string
	Connection entity.Connection
	Generation int64
	Action     providerdto.Action
	Test       entity.ConnectionTest
	Payload    json.RawMessage
	ProbeError error
}
