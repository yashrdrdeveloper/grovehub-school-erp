package events

import (
	coreevents "grovehub/libs/core/events"
	producer "grovehub/services/audit/internal/app/dto/producer"
)

// EventValidator validates each registered envelope before projection.
type EventValidator interface {
	Occurrence(raw []byte) (coreevents.Envelope[producer.Activity], error)
}
