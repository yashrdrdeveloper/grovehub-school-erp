package occurrence

import (
	"strings"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	eventtypes "grovehub/services/audit/internal/app/constants/events"
	client "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/helpers"
)

func Occurrence(raw []byte) (coreevents.Envelope[client.Activity], error) {
	event, err := helpers.DecodeEnvelope[client.Activity](raw, eventtypes.ActivityOccurred)
	if err != nil {
		return event, err
	}

	data := event.Data
	if event.EventID != data.OccurrenceID || event.AggregateID != data.AssetID ||
		(data.ActorID != "" && utils.IsInvalidUUID(data.ActorID)) ||
		(data.PersonID != "" && utils.IsInvalidUUID(data.PersonID)) ||
		data.AssetVersion < 0 || data.TenantID == "" ||
		strings.TrimSpace(data.TenantID) != data.TenantID || len(data.TenantID) > 128 ||
		data.OccurredAt.IsZero() || !event.OccurredAt.Equal(data.OccurredAt) ||
		!helpers.RegisteredOccurrence(data) {
		return event, events.ErrInvalidEvent
	}

	if data.AssetVersion > 0 && data.OccurrenceID != helpers.VersionEventID(event.ProjectID, data) {
		return event, events.ErrInvalidEvent
	}

	return event, nil
}
