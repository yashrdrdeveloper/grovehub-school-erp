package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/audit/internal/app/dto/activity"
	definitions "grovehub/services/audit/internal/app/constants/error"
	"grovehub/services/audit/internal/app/validators/activity"
	"grovehub/services/audit/internal/app/validators/activity/helpers"
)

// @Validator
type ActivityValidator struct{}

var _ activity.ActivityValidator = (*ActivityValidator)(nil)

func New() activity.ActivityValidator {
	return &ActivityValidator{}
}

func (validator *ActivityValidator) SearchRules() coreannotation.ValidationRules[dto.SearchRequest] {
	return coreannotation.ValidationRules[dto.SearchRequest]{
		Validate: func(input dto.SearchRequest) error {
			_, err := helpers.Normalize(input.RequestBody)
			return err
		},
		MapDTOError: func(error) error {
			return definitions.ErrInvalidSearch
		},
	}
}

func (validator *ActivityValidator) Normalize(input dto.Search) (coresearch.Query[string], error) {
	return helpers.Normalize(input)
}
