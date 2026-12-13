package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	coreevents "grovehub/libs/core/events"
	eventtypes "grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/helpers"
)

// @Validator
type EventValidator struct{}

var _ events.EventValidator = (*EventValidator)(nil)

func New() events.EventValidator { return &EventValidator{} }

func (*EventValidator) OccurrenceRules() coreannotation.ValidationRules[coreevents.Envelope[coreevents.AuditActivity]] {
	return coreannotation.ValidationRules[coreevents.Envelope[coreevents.AuditActivity]]{
		Normalize: helpers.NormalizeOccurrence,
		Validate:  helpers.ValidateOccurrence,
	}
}

func (validator *EventValidator) Occurrence(raw []byte) (coreevents.Envelope[coreevents.AuditActivity], error) {
	event, err := helpers.DecodeEnvelope[coreevents.AuditActivity](raw, eventtypes.ActivityOccurred)
	if err != nil {
		return event, err
	}
	return coreannotation.Process(event, validator.OccurrenceRules())
}

func (*EventValidator) DeliveryType(metadata map[string]string) string {
	return helpers.DeliveryType(metadata)
}

func (*EventValidator) MatchesDelivery(entry entity.Activity, metadata map[string]string) bool {
	return helpers.MatchesDelivery(entry, metadata)
}
