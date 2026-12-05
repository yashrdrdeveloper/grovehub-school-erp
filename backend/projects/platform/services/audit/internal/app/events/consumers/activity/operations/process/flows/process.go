package flows

import (
	messaging "grovehub/services/audit/internal/app/accessor/infrastructure"
	"grovehub/services/audit/internal/app/entity"
)

type Process struct {
	EventType string
	Message   messaging.Message
	Entry     entity.Activity
	Outcome   string
}
