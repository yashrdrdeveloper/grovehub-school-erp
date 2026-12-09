package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
	validator "grovehub/services/infrastructure/internal/app/validators/messaging"
	"grovehub/services/infrastructure/internal/app/validators/messaging/helpers"
)

type messagingValidator struct{}

func New() validator.Validator { return &messagingValidator{} }

func (validator *messagingValidator) EventRules() coreannotation.ValidationRules[dto.Event] {
	return coreannotation.ValidationRules[dto.Event]{
		Validate: helpers.ValidateEvent,
	}
}
