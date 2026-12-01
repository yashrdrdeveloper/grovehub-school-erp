package versioned

import (
	"bytes"
	"encoding/json"
	"strings"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	dto "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/helpers"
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

	for _, id := range []*string{data.ActorID, data.PersonID, data.SubjectAccountID} {
		if utils.IsNotNull(id) && utils.IsInvalidUUID(*id) {
			return event, events.ErrInvalidEvent
		}
	}

	// Canonicalize object ordering without losing integer precision.
	var details map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data.Data))
	decoder.UseNumber()
	if !json.Valid(data.Data) || decoder.Decode(&details) != nil || utils.IsNull(details) {
		return event, events.ErrInvalidEvent
	}
	projected, err := json.Marshal(details)
	if err != nil {
		return event, events.ErrInvalidEvent
	}

	event.Data.Data = projected
	return event, nil
}
