package flows

import (
	"encoding/json"

	coreevents "grovehub/libs/core/events"
	client "grovehub/services/audit/client/producer"
	"grovehub/services/audit/internal/app/entity"
)

type Produce struct {
	Event    client.Event
	Topic    string
	Entry    entity.Activity
	Envelope coreevents.Envelope[json.RawMessage]
}
