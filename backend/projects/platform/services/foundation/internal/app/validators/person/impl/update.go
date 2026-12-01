package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	validatorhelpers "grovehub/services/foundation/internal/app/validators/person/helpers"
)

func (validator *PersonValidator) UpdateRules() coreannotation.ValidationRules[persondto.UpdatePersonRequest] {
	return coreannotation.ValidationRules[persondto.UpdatePersonRequest]{
		Normalize:   validatorhelpers.NormalizeUpdatePersonRequest,
		Validate:    validatorhelpers.ValidateUpdatePersonRequest,
		MapDTOError: validatorhelpers.MapPersonDTOError,
	}
}
