package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	validatorhelpers "grovehub/services/foundation/internal/app/validators/person/helpers"
)

func (validator *PersonValidator) CreateRules() coreannotation.ValidationRules[persondto.CreatePersonRequest] {
	return coreannotation.ValidationRules[persondto.CreatePersonRequest]{
		Normalize:   validatorhelpers.NormalizeCreatePersonRequest,
		Validate:    validatorhelpers.ValidateCreatePersonRequest,
		MapDTOError: validatorhelpers.MapPersonDTOError,
	}
}
