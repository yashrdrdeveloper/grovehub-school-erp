package occurrence

import (
	"encoding/json"
	"strings"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	eventtypes "grovehub/services/audit/internal/app/constants/events"
	client "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/constants"
	"grovehub/services/audit/internal/app/validators/events/helpers"
)

func Occurrence(raw []byte) (coreevents.Envelope[client.Activity], error) {
	var event coreevents.Envelope[client.Activity]
	if len(raw) > constants.MaxPayloadBytes || json.Unmarshal(raw, &event) != nil ||
		event.EventType != eventtypes.ActivityOccurred || event.Version != constants.EnvelopeVersion {
		return event, events.ErrInvalidEvent
	}

	data := event.Data
	if utils.IsInvalidUUID(event.ProjectID) || utils.IsInvalidUUID(data.OccurrenceID) || event.EventID != data.OccurrenceID ||
		utils.IsInvalidUUID(data.AssetID) || event.AggregateID != data.AssetID ||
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
