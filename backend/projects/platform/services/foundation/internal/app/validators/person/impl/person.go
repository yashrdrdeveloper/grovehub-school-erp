package impl

import foundationvalidators "grovehub/services/foundation/internal/app/validators/person"

import (
	coreannotation "grovehub/libs/core/annotation"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	validatorhelpers "grovehub/services/foundation/internal/app/validators/person/helpers"
)

type PersonValidator struct{}

var _ foundationvalidators.PersonValidator = (*PersonValidator)(nil)

func NewPersonValidator() foundationvalidators.PersonValidator {
	return &PersonValidator{}
}

func (*PersonValidator) GetRules() coreannotation.ValidationRules[persondto.GetPersonByGIDRequest] {
	return coreannotation.ValidationRules[persondto.GetPersonByGIDRequest]{Normalize: validatorhelpers.NormalizeGetPersonRequest}
}

func (*PersonValidator) DeactivateRules() coreannotation.ValidationRules[persondto.DeactivatePersonRequest] {
	return coreannotation.ValidationRules[persondto.DeactivatePersonRequest]{Normalize: validatorhelpers.NormalizeDeactivatePersonRequest}
}
