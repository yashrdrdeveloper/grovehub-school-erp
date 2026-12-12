package helpers

import (
	"encoding/json"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	apperrors "grovehub/services/audit/internal/app/constants/error"
	"grovehub/services/audit/internal/app/validators/events/constants"
)

// DecodeEnvelope validates the transport-independent envelope before any
// schema-specific payload rules run. It does not establish source authority.
func DecodeEnvelope[T any](raw []byte, expectedType string) (coreevents.Envelope[T], error) {
	var event coreevents.Envelope[T]
	if len(raw) > constants.MaxPayloadBytes || json.Unmarshal(raw, &event) != nil ||
		event.EventType != expectedType || event.Version != constants.EnvelopeVersion ||
		utils.IsInvalidUUID(event.ProjectID) || utils.IsInvalidUUID(event.EventID) ||
		utils.IsInvalidUUID(event.AggregateID) || event.OccurredAt.IsZero() {
		return event, apperrors.ErrInvalidEvent
	}
	return event, nil
}
