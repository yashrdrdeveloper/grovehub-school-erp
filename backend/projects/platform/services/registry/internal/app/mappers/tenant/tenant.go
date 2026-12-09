package tenant

import (
	dto "grovehub/services/registry/internal/app/dto/tenant"
	"grovehub/services/registry/internal/app/entity"
)

// @Mapper TenantMapper
type Mapper interface {
	// @Mapping ProjectID=value.ProjectID
	// @Mapping TenantID=value.TenantID
	// @Mapping ExternalReference=value.ExternalReference
	// @Mapping SessionGeneration=value.SessionGeneration
	// @Mapping Status=value.Status
	// @Mapping Version=value.Version
	// @Mapping CreatedAt=value.CreatedAt
	// @Mapping UpdatedAt=value.UpdatedAt
	ToResponse(value entity.Tenant) dto.Response
}
