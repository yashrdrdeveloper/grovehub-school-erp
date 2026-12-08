package tenant

import (
	"grovehub/services/registry/internal/app/dto/tenant"
	"grovehub/services/registry/internal/app/entity"
)

func ToResponse(value entity.Tenant) tenant.Response {
	return tenant.Response{
		ProjectID:         value.ProjectID,
		TenantID:          value.TenantID,
		ExternalReference: value.ExternalReference,
		SessionGeneration: value.SessionGeneration,
		Status:            value.Status,
		Version:           value.Version,
		CreatedAt:         value.CreatedAt,
		UpdatedAt:         value.UpdatedAt,
	}
}
