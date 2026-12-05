package occurrence

import (
	"bytes"
	"encoding/json"
	"io"

	coreevents "grovehub/libs/core/events"
	eventtypes "grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/constants"
	"grovehub/services/audit/internal/app/validators/events/helpers"
	validationhelpers "grovehub/services/audit/internal/app/validators/helpers"
)

func Occurrence(raw []byte) (coreevents.Envelope[coreevents.AuditActivity], error) {
	event, err := helpers.DecodeEnvelope[coreevents.AuditActivity](raw, eventtypes.ActivityOccurred)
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
		!helpers.ValidActivityToken(data.Operation) || len(data.Data) > constants.MaxPayloadBytes {
		return event, events.ErrInvalidEvent
	}
	canonical, err := canonicalObject(data.Data)
	if err != nil {
		return event, err
	}
	event.Data.Data = canonical

	if data.AssetVersion > 0 && data.OccurrenceID != coreevents.VersionedAuditEventID(event.ProjectID, data) {
		return event, events.ErrInvalidEvent
	}

	return event, nil
}

func canonicalObject(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 {
		return json.RawMessage(`{}`), nil
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value map[string]any
	if err := decoder.Decode(&value); err != nil || value == nil {
		return nil, events.ErrInvalidEvent
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, events.ErrInvalidEvent
	}
	canonical, err := json.Marshal(value)
	if err != nil || len(canonical) > constants.MaxPayloadBytes {
		return nil, events.ErrInvalidEvent
	}
	return canonical, nil
}
