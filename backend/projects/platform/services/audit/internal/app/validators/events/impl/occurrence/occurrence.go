package occurrence

import (
	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	eventtypes "grovehub/services/audit/internal/app/constants/events"
	client "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/events/identity"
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
		!validOptionalIDs(data.ActorID, data.PersonID, data.SubjectAccountID) ||
		data.AssetVersion < 0 || !helpers.ValidTenantID(data.TenantID) ||
		data.OccurredAt.IsZero() || !event.OccurredAt.Equal(data.OccurredAt) ||
		!helpers.ValidSource(data.Source) ||
		!helpers.ValidActivityToken(data.AssetType) ||
		!helpers.ValidActivityToken(data.Operation) {
		return event, events.ErrInvalidEvent
	}

	if data.AssetVersion > 0 && data.OccurrenceID != identity.VersionEventID(event.ProjectID, data) {
		return event, events.ErrInvalidEvent
	}

	return event, nil
}

func validOptionalIDs(values ...string) bool {
	for _, value := range values {
		if utils.IsNotEmpty(value) && utils.IsInvalidUUID(value) {
			return false
		}
	}

	return true
}
