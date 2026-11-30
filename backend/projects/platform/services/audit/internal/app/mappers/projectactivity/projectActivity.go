package projectactivity

import (
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/entity"
)

// @Mapper ProjectActivityMapper
type ProjectActivityMapper interface {
	ToEntity(projectID, workloadID string, input dto.Input) entity.ProjectActivity
	ToResponse(value entity.ProjectActivity) dto.Response

	// @Mapping EventID=value.EventID
	// @Mapping ActorID=value.ActorID
	// @Mapping ResourceID=value.ResourceID
	// @Mapping Operation=value.Operation
	// @Mapping OccurredAt=value.OccurredAt
	// @Mapping CorrelationID=value.CorrelationID
	ToInput(value entity.ProjectActivity) dto.Input
}
