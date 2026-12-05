package impl

import (
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	"grovehub/services/identity/internal/app/validators/accountrole"
)

// @Validator
type Validator struct{}

var _ accountrole.Validator = (*Validator)(nil)

func New() accountrole.Validator {
	return &Validator{}
}

func (*Validator) NormalizeID(value string) (string, error) {
	return accountrole.NormalizeID(value)
}

func (*Validator) NormalizeReplace(request dto.Replace) (dto.Replace, error) {
	return accountrole.NormalizeReplace(request)
}
