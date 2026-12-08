package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/identity/internal/app/dto/role"
	"grovehub/services/identity/internal/app/validators/role/helpers"
)

func (validator *RoleValidator) CreateDraftRules() coreannotation.ValidationRules[dto.CreateDraft] {
	return coreannotation.ValidationRules[dto.CreateDraft]{
		Normalize: helpers.NormalizeCreateDraft,
		Validate:  helpers.ValidateCreateDraft,
	}
}
