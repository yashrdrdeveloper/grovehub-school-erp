package impl

import (
	coreevents "grovehub/libs/core/events"
	"grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/impl/occurrence"
)

// @Validator
type EventValidator struct{}

var _ events.EventValidator = (*EventValidator)(nil)

func New() events.EventValidator {
	return &EventValidator{}
}

func (validator *EventValidator) Occurrence(raw []byte) (coreevents.Envelope[coreevents.AuditActivity], error) {
	return occurrence.Occurrence(raw)
}
