package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	contract "grovehub/services/identity/internal/app/validators/authentication"
	"grovehub/services/identity/internal/app/validators/authentication/helpers"
)

// @Validator
type Validator struct{}

var _ contract.Validator = Validator{}

func New() contract.Validator { return Validator{} }

func (Validator) LoginRules() coreannotation.ValidationRules[authdto.Login] {
	return coreannotation.ValidationRules[authdto.Login]{Normalize: helpers.NormalizeLogin, Validate: helpers.ValidateLogin}
}

func (Validator) ForgotRules() coreannotation.ValidationRules[authdto.ForgotPassword] {
	return coreannotation.ValidationRules[authdto.ForgotPassword]{Normalize: helpers.NormalizeForgot, Validate: helpers.ValidateForgot}
}
