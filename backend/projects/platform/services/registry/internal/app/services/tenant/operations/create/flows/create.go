package flows

import (
	dto "grovehub/services/registry/internal/app/dto/tenant"
	"grovehub/services/registry/internal/app/entity"
)

type Create struct {
	ProjectID string
	Input     dto.CreateInput
	Value     entity.Tenant
}
