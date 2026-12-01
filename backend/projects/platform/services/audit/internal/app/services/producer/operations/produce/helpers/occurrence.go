package helpers

import (
	"encoding/json"

	"grovehub/libs/core/utils"
	dto "grovehub/services/audit/internal/app/dto/producer"
	validator "grovehub/services/audit/internal/app/validators/events"
	validationhelpers "grovehub/services/audit/internal/app/validators/events/helpers"
)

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
