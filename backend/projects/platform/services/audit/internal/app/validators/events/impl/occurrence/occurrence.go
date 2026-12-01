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
		(utils.IsNotEmpty(data.ActorID) && utils.IsInvalidUUID(data.ActorID)) ||
		(utils.IsNotEmpty(data.PersonID) && utils.IsInvalidUUID(data.PersonID)) ||
		(utils.IsNotEmpty(data.SubjectAccountID) && utils.IsInvalidUUID(data.SubjectAccountID)) ||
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
