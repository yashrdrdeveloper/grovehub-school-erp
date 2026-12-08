package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/registry/internal/app/dto/project"
	contract "grovehub/services/registry/internal/app/validators/project"
	"grovehub/services/registry/internal/app/validators/project/helpers"
)

func (validator *ProjectValidator) GetRules() coreannotation.ValidationRules[dto.GetRequest] {
	return coreannotation.ValidationRules[dto.GetRequest]{Validate: helpers.ValidateGet}
}

func (validator *ProjectValidator) CreateRules() coreannotation.ValidationRules[dto.CreateRequest] {
	return coreannotation.ValidationRules[dto.CreateRequest]{Validate: helpers.ValidateCreate}
}

func (validator *ProjectValidator) StatusRules() coreannotation.ValidationRules[dto.StatusRequest] {
	return coreannotation.ValidationRules[dto.StatusRequest]{Validate: helpers.ValidateStatus}
}

// @Validator
type ProjectValidator struct{}

var _ contract.Validator = (*ProjectValidator)(nil)

func NewProjectValidator() contract.Validator { return &ProjectValidator{} }
