package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	accountvalidator "grovehub/services/identity/internal/app/validators/account"
	"grovehub/services/identity/internal/app/validators/account/helpers"
)

// @Validator
type Validator struct{}

var _ accountvalidator.Validator = Validator{}

func New() accountvalidator.Validator {
	return Validator{}
}

func (Validator) GetRules() coreannotation.ValidationRules[accountdto.GetRequest] {
	return coreannotation.ValidationRules[accountdto.GetRequest]{Normalize: helpers.NormalizeGetRequest}
}
