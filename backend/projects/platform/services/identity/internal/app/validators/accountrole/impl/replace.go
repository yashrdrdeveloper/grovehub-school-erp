package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	"grovehub/services/identity/internal/app/validators/accountrole/helpers"
)

func (validator *AccountRoleValidator) ReplaceRules() coreannotation.ValidationRules[dto.Replace] {
	return coreannotation.ValidationRules[dto.Replace]{
		Normalize: helpers.NormalizeReplace,
		Validate:  helpers.ValidateReplace,
	}
}
