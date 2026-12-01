package versioned

import (
	"strings"

	coreevents "grovehub/libs/core/events"
	dto "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/helpers"
	validationhelpers "grovehub/services/audit/internal/app/validators/helpers"
)

// Validate checks the normalized versioned envelope and canonicalizes its
// JSON object without changing numeric precision or event identity.
func Validate(kind string, raw []byte) (coreevents.Envelope[dto.Projection], error) {
	event, err := helpers.DecodeEnvelope[dto.Projection](raw, kind)
	if err != nil {
		return event, err
	}

	data := event.Data
	if !helpers.ValidTenantID(data.TenantID) ||
		!helpers.ValidSource(data.Source) || !strings.HasPrefix(kind, data.Source+".") ||
		!helpers.ValidActivityToken(data.AssetType) || !helpers.ValidActivityToken(data.Operation) ||
		data.AssetVersion < 1 {
		return event, events.ErrInvalidEvent
	}

	if !validationhelpers.ValidNullableIDs(data.ActorID, data.PersonID, data.SubjectAccountID) {
		return event, events.ErrInvalidEvent
	}

	projected, err := canonicalize(data.Data)
	if err != nil {
		return event, err
	}

	event.Data.Data = projected
	return event, nil
}
