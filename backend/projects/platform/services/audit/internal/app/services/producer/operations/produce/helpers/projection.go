package helpers

import (
	"grovehub/libs/core/utils"
	"encoding/json"

	"grovehub/services/audit/internal/app/constants/events"
	dto "grovehub/services/audit/internal/app/dto/producer"
	validator "grovehub/services/audit/internal/app/validators/events"
	validationhelpers "grovehub/services/audit/internal/app/validators/events/helpers"
)

// ProjectPayload applies the owning service's policy before storage projection.
func ProjectPayload(event dto.Event, policy dto.Policy) ([]byte, error) {
	if utils.IsEmpty(policy.Source) {
		return nil, validator.ErrInvalidEvent
	}

	if event.Type == events.ActivityOccurred {
		return projectOccurrence(event, policy)
	}

	return projectVersioned(event, policy)
}

func projectOccurrence(event dto.Event, policy dto.Policy) ([]byte, error) {
	envelope, err := validationhelpers.DecodeEnvelope[dto.Activity](event.Payload, event.Type)
	if err != nil {
		return nil, err
	}

	// Visibility is assigned by trusted service policy, not the input.
	supplied := envelope.Data.SubjectAccountID
	envelope.Data.SubjectAccountID = ""

	if utils.IsNull(policy.ValidateActivity) || !policy.ValidateActivity(envelope.Data) {
		return nil, validator.ErrInvalidEvent
	}

	if utils.IsNotNull(policy.SubjectAccount) {
		envelope.Data.SubjectAccountID = policy.SubjectAccount(envelope.Data)
	}

	if utils.IsNotEmpty(supplied) && supplied != envelope.Data.SubjectAccountID {
		return nil, validator.ErrInvalidEvent
	}

	payload, err := json.Marshal(envelope)
	if err != nil {
		return nil, validator.ErrInvalidEvent
	}

	return payload, nil
}

func projectVersioned(event dto.Event, policy dto.Policy) ([]byte, error) {
	envelope, err := validationhelpers.DecodeEnvelope[json.RawMessage](event.Payload, event.Type)
	if err != nil {
		return nil, err
	}

	if utils.IsNull(policy.ProjectEvent) {
		return nil, validator.ErrInvalidEvent
	}

	projection, ok := policy.ProjectEvent(event)
	if !ok || projection.Source != policy.Source {
		return nil, validator.ErrInvalidEvent
	}

	envelope.Data, err = json.Marshal(projection)
	if err != nil {
		return nil, validator.ErrInvalidEvent
	}

	payload, err := json.Marshal(envelope)
	if err != nil {
		return nil, validator.ErrInvalidEvent
	}

	return payload, nil
}
