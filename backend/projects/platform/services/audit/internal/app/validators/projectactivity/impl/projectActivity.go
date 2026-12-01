package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	definitions "grovehub/services/audit/internal/app/constants/error"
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
		MapDTOError: invalidDTO,
		Validate: func(input dto.Input) error {
			if !helpers.ValidInput(input) {
				return coreerrors.NewError(definitions.ProjectActivityInvalid)
			}
			return nil
		},
	}
}

func (validator *ProjectActivityValidator) SearchRules() coreannotation.ValidationRules[dto.SearchInput] {
	return coreannotation.ValidationRules[dto.SearchInput]{
		MapDTOError: invalidDTO,
		Validate: func(input dto.SearchInput) error {
			if !helpers.ValidSearch(input) {
				return coreerrors.NewError(definitions.ProjectActivityInvalid)
			}
			return nil
		},
	}
}

func invalidDTO(error) error {
	return coreerrors.NewError(definitions.ProjectActivityInvalid)
}
