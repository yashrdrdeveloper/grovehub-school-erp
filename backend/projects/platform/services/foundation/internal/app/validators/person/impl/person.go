package impl

import foundationvalidators "grovehub/services/foundation/internal/app/validators/person"

type PersonValidator struct{}

var _ foundationvalidators.PersonValidator = (*PersonValidator)(nil)

func NewPersonValidator() foundationvalidators.PersonValidator {
	return &PersonValidator{}
}
