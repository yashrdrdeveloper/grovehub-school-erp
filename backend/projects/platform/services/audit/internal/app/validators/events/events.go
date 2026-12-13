package events

import (
	coreannotation "grovehub/libs/core/annotation"
	coreevents "grovehub/libs/core/events"
	"grovehub/services/audit/internal/app/entity"
)

// EventValidator validates generic Audit Activity envelopes before projection.
type EventValidator interface {
	OccurrenceRules() coreannotation.ValidationRules[coreevents.Envelope[coreevents.AuditActivity]]
	Occurrence(raw []byte) (coreevents.Envelope[coreevents.AuditActivity], error)
	DeliveryType(map[string]string) string
	MatchesDelivery(entity.Activity, map[string]string) bool
}
