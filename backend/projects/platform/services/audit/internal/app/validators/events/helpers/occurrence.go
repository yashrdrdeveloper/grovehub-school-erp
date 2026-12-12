package helpers

import (
	"bytes"
	"encoding/json"
	"io"

	coreevents "grovehub/libs/core/events"
	apperrors "grovehub/services/audit/internal/app/constants/error"
	"grovehub/services/audit/internal/app/validators/events/constants"
	validationhelpers "grovehub/services/audit/internal/app/validators/helpers"
)

func NormalizeOccurrence(event coreevents.Envelope[coreevents.AuditActivity]) (coreevents.Envelope[coreevents.AuditActivity], error) {
	canonical, err := canonicalObject(event.Data.Data)
	if err != nil {
		return event, err
	}
	event.Data.Data = canonical
	return event, nil
}

func ValidateOccurrence(event coreevents.Envelope[coreevents.AuditActivity]) error {
	data := event.Data
	if event.EventID != data.OccurrenceID || event.AggregateID != data.AssetID ||
		!validationhelpers.ValidOptionalIDs(data.ActorID, data.PersonID, data.SubjectAccountID) ||
		data.AssetVersion < 0 || !ValidTenantID(data.TenantID) ||
		data.OccurredAt.IsZero() || !event.OccurredAt.Equal(data.OccurredAt) ||
		!ValidSource(data.Source) || !ValidActivityToken(data.AssetType) ||
		!ValidActivityToken(data.Operation) || len(data.Data) > constants.MaxPayloadBytes {
		return apperrors.ErrInvalidEvent
	}
	if data.AssetVersion > 0 && data.OccurrenceID != coreevents.VersionedAuditEventID(event.ProjectID, data) {
		return apperrors.ErrInvalidEvent
	}
	return nil
}

func canonicalObject(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) > constants.MaxPayloadBytes {
		return nil, apperrors.ErrInvalidEvent
	}
	if len(raw) == 0 {
		return json.RawMessage(`{}`), nil
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value map[string]any
	if err := decoder.Decode(&value); err != nil || value == nil {
		return nil, apperrors.ErrInvalidEvent
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, apperrors.ErrInvalidEvent
	}
	canonical, err := json.Marshal(value)
	if err != nil || len(canonical) > constants.MaxPayloadBytes {
		return nil, apperrors.ErrInvalidEvent
	}
	return canonical, nil
}
