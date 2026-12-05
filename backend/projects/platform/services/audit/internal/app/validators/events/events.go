package events

import (
	coreevents "grovehub/libs/core/events"
)

// EventValidator validates generic Audit Activity envelopes before projection.
type EventValidator interface {
	Occurrence(raw []byte) (coreevents.Envelope[coreevents.AuditActivity], error)
}
