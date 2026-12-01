package impl

import accountvalidator "grovehub/services/identity/internal/app/validators/account"

// @Validator
type Validator struct{}

var _ accountvalidator.Validator = Validator{}

func New() accountvalidator.Validator {
	return Validator{}
}
