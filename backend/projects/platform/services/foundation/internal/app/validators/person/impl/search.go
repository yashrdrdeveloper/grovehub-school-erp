package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	validatorhelpers "grovehub/services/foundation/internal/app/validators/person/helpers"
)

func (validator *PersonValidator) SearchRules() coreannotation.ValidationRules[persondto.SearchPersonsRequest] {
	return coreannotation.ValidationRules[persondto.SearchPersonsRequest]{
		Validate: validatorhelpers.ValidateSearchPersonRequest,
	}
}
