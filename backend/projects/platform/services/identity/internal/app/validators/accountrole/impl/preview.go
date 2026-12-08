package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	"grovehub/services/identity/internal/app/validators/accountrole/helpers"
)

func (validator *AccountRoleValidator) PreviewRules() coreannotation.ValidationRules[dto.PreviewRequest] {
	return coreannotation.ValidationRules[dto.PreviewRequest]{
		Normalize: helpers.NormalizePreview,
		Validate:  helpers.ValidatePreview,
	}
}
