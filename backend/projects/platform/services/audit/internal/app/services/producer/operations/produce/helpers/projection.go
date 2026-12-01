package helpers

import (
	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/constants/events"
	dto "grovehub/services/audit/internal/app/dto/producer"
	validator "grovehub/services/audit/internal/app/validators/events"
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
