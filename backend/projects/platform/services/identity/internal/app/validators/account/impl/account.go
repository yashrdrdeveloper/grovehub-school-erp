package impl

import accountvalidator "grovehub/services/identity/internal/app/validators/account"

// @Validator
type Validator struct {
	normalizedSearch bool
}

var _ accountvalidator.Validator = Validator{}

func New() accountvalidator.Validator {
	return Validator{}
}

func NewNormalized() accountvalidator.Validator {
	return Validator{normalizedSearch: true}
}
