package flows

import (
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/infrastructure/client/messaging"
)

type Process struct {
	EventType string
	Message   messaging.Message
	Entry     entity.Activity
	Outcome   string
}
