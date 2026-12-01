package flows

import (
	"encoding/json"

	coreevents "grovehub/libs/core/events"
	dto "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/entity"
)

type Produce struct {
	Event    dto.Event
	Topic    string
	Entry    entity.Activity
	Envelope coreevents.Envelope[json.RawMessage]
}
