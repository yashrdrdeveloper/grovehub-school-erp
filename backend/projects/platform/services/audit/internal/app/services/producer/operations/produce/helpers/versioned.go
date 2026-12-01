package helpers

import (
	"encoding/json"

	"grovehub/libs/core/utils"
	dto "grovehub/services/audit/internal/app/dto/producer"
	validator "grovehub/services/audit/internal/app/validators/events"
	validationhelpers "grovehub/services/audit/internal/app/validators/events/helpers"
)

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
