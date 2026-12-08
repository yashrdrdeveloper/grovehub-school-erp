package impl

import (
	"time"

	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/registry/internal/app/dto/workload"
	contract "grovehub/services/registry/internal/app/validators/workload"
	"grovehub/services/registry/internal/app/validators/workload/helpers"
)

// @Validator
type WorkloadValidator struct{}

var _ contract.Validator = (*WorkloadValidator)(nil)

func NewWorkloadValidator() contract.Validator { return &WorkloadValidator{} }

func (*WorkloadValidator) CreateRules() coreannotation.ValidationRules[dto.CreateRequest] {
	return coreannotation.ValidationRules[dto.CreateRequest]{Validate: helpers.ValidateCreate}
}

func (*WorkloadValidator) GetRules() coreannotation.ValidationRules[dto.GetRequest] {
	return coreannotation.ValidationRules[dto.GetRequest]{Validate: helpers.ValidateGet}
}

func (*WorkloadValidator) StatusRules() coreannotation.ValidationRules[dto.StatusRequest] {
	return coreannotation.ValidationRules[dto.StatusRequest]{Validate: helpers.ValidateStatus}
}

func (*WorkloadValidator) KeyRules(now time.Time) coreannotation.ValidationRules[dto.KeyInput] {
	return coreannotation.ValidationRules[dto.KeyInput]{Validate: func(input dto.KeyInput) error { return helpers.ValidateKey(input, now) }}
}

func (*WorkloadValidator) DecodePublicKey(input dto.KeyInput) ([]byte, error) {
	return helpers.DecodePublicKey(input)
}

func (*WorkloadValidator) RevokeKeyRules() coreannotation.ValidationRules[dto.RevokeKeyRequest] {
	return coreannotation.ValidationRules[dto.RevokeKeyRequest]{Validate: helpers.ValidateRevokeKey}
}

func (*WorkloadValidator) GrantRules() coreannotation.ValidationRules[dto.GrantRequest] {
	return coreannotation.ValidationRules[dto.GrantRequest]{Validate: helpers.ValidateGrant}
}

func (*WorkloadValidator) RevokeGrantRules() coreannotation.ValidationRules[dto.RevokeGrantRequest] {
	return coreannotation.ValidationRules[dto.RevokeGrantRequest]{Validate: helpers.ValidateRevokeGrant}
}
