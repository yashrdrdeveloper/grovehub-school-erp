package impl

import (
	coreevents "grovehub/libs/core/events"
	producer "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/impl/occurrence"
	"grovehub/services/audit/internal/app/validators/events/impl/versioned"
)

// @Validator
type EventValidator struct{}

var _ events.EventValidator = (*EventValidator)(nil)

func New() events.EventValidator {
	return &EventValidator{}
}

func (validator *EventValidator) Occurrence(raw []byte) (coreevents.Envelope[producer.Activity], error) {
	return occurrence.Occurrence(raw)
}

func (validator *EventValidator) Versioned(kind string, raw []byte) (coreevents.Envelope[producer.Projection], error) {
	return versioned.Validate(kind, raw)
}
