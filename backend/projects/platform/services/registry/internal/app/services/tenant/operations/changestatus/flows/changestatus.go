package flows

import (
	dto "grovehub/services/registry/internal/app/dto/tenant"
	"grovehub/services/registry/internal/app/entity"
)

type ChangeStatus struct {
	ProjectID, TenantID string
	Input               dto.StatusInput
	Result              entity.Tenant
}
