package workload

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/registry/internal/app/dto/workload"
	"time"
)

type Validator interface {
	CreateRules() coreannotation.ValidationRules[dto.CreateRequest]
	GetRules() coreannotation.ValidationRules[dto.GetRequest]
	StatusRules() coreannotation.ValidationRules[dto.StatusRequest]
	KeyRules(now time.Time) coreannotation.ValidationRules[dto.KeyInput]
	DecodePublicKey(input dto.KeyInput) ([]byte, error)
	RevokeKeyRules() coreannotation.ValidationRules[dto.RevokeKeyRequest]
	GrantRules() coreannotation.ValidationRules[dto.GrantRequest]
	RevokeGrantRules() coreannotation.ValidationRules[dto.RevokeGrantRequest]
}
