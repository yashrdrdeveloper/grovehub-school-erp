package tenant

import (
	coreannotation "grovehub/libs/core/annotation"
	dto "grovehub/services/registry/internal/app/dto/tenant"
)

type Validator interface {
	GetRules() coreannotation.ValidationRules[dto.GetRequest]
	CreateRules() coreannotation.ValidationRules[dto.CreateRequest]
	StatusRules() coreannotation.ValidationRules[dto.StatusRequest]
}
