package events

import (
	coreevents "grovehub/libs/core/events"
	dto "grovehub/services/audit/internal/app/dto/events"
	producer "grovehub/services/audit/internal/app/dto/producer"
)

// EventValidator validates each registered envelope before projection.
type EventValidator interface {
	Identity(expectedType, assetType string, raw []byte) (coreevents.Envelope[dto.Payload], string, error)
	Invitation(raw []byte) (coreevents.Envelope[producer.InvitationEvent], error)
	Occurrence(raw []byte) (coreevents.Envelope[producer.Activity], error)
}
