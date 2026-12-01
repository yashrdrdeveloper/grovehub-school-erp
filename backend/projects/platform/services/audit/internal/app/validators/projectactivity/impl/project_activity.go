package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/validators/projectactivity"
	"grovehub/services/audit/internal/app/validators/projectactivity/helpers"
)

// @Validator
type ProjectActivityValidator struct{}

var _ projectactivity.ProjectActivityValidator = (*ProjectActivityValidator)(nil)

func New() projectactivity.ProjectActivityValidator {
	return &ProjectActivityValidator{}
}

func (validator *ProjectActivityValidator) WriteRules() coreannotation.ValidationRules[dto.Input] {
	return coreannotation.ValidationRules[dto.Input]{
		MapDTOError: helpers.InvalidDTO,
		Validate:    helpers.ValidateWrite,
	}
}

func (validator *ProjectActivityValidator) SearchRules() coreannotation.ValidationRules[dto.SearchInput] {
	return coreannotation.ValidationRules[dto.SearchInput]{
		MapDTOError: helpers.InvalidDTO,
		Validate:    helpers.ValidateSearch,
	}
}
