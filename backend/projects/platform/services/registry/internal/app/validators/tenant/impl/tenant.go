package impl

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/registry/internal/app/dto/tenant"
	contract "grovehub/services/registry/internal/app/validators/tenant"
	"grovehub/services/registry/internal/app/validators/tenant/helpers"
)

func (validator *TenantValidator) GetRules() coreannotation.ValidationRules[dto.GetRequest] {
	return coreannotation.ValidationRules[dto.GetRequest]{Validate: helpers.ValidateGet}
}

func (validator *TenantValidator) CreateRules() coreannotation.ValidationRules[dto.CreateRequest] {
	return coreannotation.ValidationRules[dto.CreateRequest]{Validate: helpers.ValidateCreate}
}

func (validator *TenantValidator) StatusRules() coreannotation.ValidationRules[dto.StatusRequest] {
	return coreannotation.ValidationRules[dto.StatusRequest]{Validate: helpers.ValidateStatus}
}

// @Validator
type TenantValidator struct{}

var _ contract.Validator = (*TenantValidator)(nil)

func NewTenantValidator() contract.Validator { return &TenantValidator{} }
