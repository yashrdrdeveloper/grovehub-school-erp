package flows

import (
	"encoding/json"

	"grovehub/services/integration/internal/app/entity"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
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
