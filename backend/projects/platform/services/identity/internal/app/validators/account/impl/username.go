package impl

import (
	coreannotation "grovehub/libs/core/annotation"

	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/validators/account/helpers"
)

func (Validator) UpdateRules() coreannotation.ValidationRules[dto.Update] {
	return coreannotation.ValidationRules[dto.Update]{Normalize: helpers.NormalizeUpdate, Validate: helpers.ValidateUpdate}
}
