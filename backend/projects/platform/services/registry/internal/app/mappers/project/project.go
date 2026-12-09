package project

import (
	dto "grovehub/services/registry/internal/app/dto/project"
	"grovehub/services/registry/internal/app/entity"
)

// @Mapper ProjectMapper
type Mapper interface {
	// @Mapping ProjectID=value.ProjectID
	// @Mapping Code=value.Code
	// @Mapping Name=value.Name
	// @Mapping Status=value.Status
	// @Mapping Version=value.Version
	// @Mapping CreatedAt=value.CreatedAt
	// @Mapping UpdatedAt=value.UpdatedAt
	ToResponse(value entity.Project) dto.Response
}
