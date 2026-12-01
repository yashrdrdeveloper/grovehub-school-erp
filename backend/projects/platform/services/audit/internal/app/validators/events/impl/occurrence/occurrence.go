package occurrence

import (
	coreevents "grovehub/libs/core/events"
	eventtypes "grovehub/services/audit/internal/app/constants/events"
	dto "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/events/identity"
	"grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/helpers"
	validationhelpers "grovehub/services/audit/internal/app/validators/helpers"
)

func Occurrence(raw []byte) (coreevents.Envelope[dto.Activity], error) {
	event, err := helpers.DecodeEnvelope[dto.Activity](raw, eventtypes.ActivityOccurred)
	if err != nil {
		return event, err
	}

	data := event.Data
	if event.EventID != data.OccurrenceID || event.AggregateID != data.AssetID ||
		!validationhelpers.ValidOptionalIDs(data.ActorID, data.PersonID, data.SubjectAccountID) ||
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
