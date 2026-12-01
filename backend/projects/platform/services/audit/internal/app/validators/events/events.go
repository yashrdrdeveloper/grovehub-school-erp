package events

import (
	coreevents "grovehub/libs/core/events"
	producer "grovehub/services/audit/internal/app/dto/producer"
)

// EventValidator validates occurrence and normalized versioned envelopes before projection.
type EventValidator interface {
	Occurrence(raw []byte) (coreevents.Envelope[producer.Activity], error)
	Versioned(kind string, raw []byte) (coreevents.Envelope[producer.Projection], error)
}
