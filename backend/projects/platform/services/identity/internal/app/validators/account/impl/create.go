package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/validators/account/helpers"
)

func (Validator) CreateRules() coreannotation.ValidationRules[accountdto.Create] {
	return coreannotation.ValidationRules[accountdto.Create]{Normalize: helpers.NormalizeCreate, Validate: helpers.ValidateCreate}
}
