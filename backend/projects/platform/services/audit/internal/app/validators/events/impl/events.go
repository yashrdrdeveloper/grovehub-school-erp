package impl

import (
	coreevents "grovehub/libs/core/events"
	dto "grovehub/services/audit/internal/app/dto/events"
	producer "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/impl/identity"
	"grovehub/services/audit/internal/app/validators/events/impl/invitation"
	"grovehub/services/audit/internal/app/validators/events/impl/occurrence"
)

type EventValidator struct{}

var _ events.EventValidator = (*EventValidator)(nil)

func New() events.EventValidator {
	return &EventValidator{}
}

func (validator *EventValidator) Identity(expectedType, assetType string, raw []byte) (coreevents.Envelope[dto.Payload], string, error) {
	return identity.Identity(expectedType, assetType, raw)
}

func (validator *EventValidator) Invitation(raw []byte) (coreevents.Envelope[producer.InvitationEvent], error) {
	return invitation.Invitation(raw)
}

func (validator *EventValidator) Occurrence(raw []byte) (coreevents.Envelope[producer.Activity], error) {
	return occurrence.Occurrence(raw)
}
