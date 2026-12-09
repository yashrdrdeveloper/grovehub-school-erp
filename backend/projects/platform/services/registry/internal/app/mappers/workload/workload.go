package workload

import (
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
)

// @Mapper WorkloadMapper
type Mapper interface {
	// @Mapping WorkloadID=value.WorkloadID
	// @Mapping ProjectID=value.ProjectID
	// @Mapping Subject=value.Subject
	// @Mapping Issuer=value.Issuer
	// @Mapping Status=value.Status
	// @Mapping Version=value.Version
	// @Mapping CreatedAt=value.CreatedAt
	// @Mapping UpdatedAt=value.UpdatedAt
	ToResponse(value entity.Workload) dto.Response
}
