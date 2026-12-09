package projectactivity

import (
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/entity"
	mapperinput "grovehub/services/audit/internal/app/mappers/projectactivity/input"
)

// @Mapper ProjectActivityMapper
type ProjectActivityMapper interface {
	ToEntity(projectID, workloadID string, input dto.Input) entity.ProjectActivity

	// @Mapping ProjectID=value.ProjectID
	// @Mapping WorkloadID=value.WorkloadID
	// @Mapping EventID=value.Input.EventID
	// @Mapping ActorID=value.Input.ActorID
	// @Mapping ResourceID=value.Input.ResourceID
	// @Mapping Operation=value.Input.Operation
	// @Mapping OccurredAt=mapper.normalizeOccurredAt(value.Input.OccurredAt)
	// @Mapping CorrelationID=value.Input.CorrelationID
	MapEntity(value mapperinput.EntityInput) entity.ProjectActivity
	// @Mapping Input=mapper.ToInput(value)
	// @Mapping ProjectID=value.ProjectID
	// @Mapping WorkloadID=value.WorkloadID
	ToResponse(value entity.ProjectActivity) dto.Response

	// @Mapping EventID=value.EventID
	// @Mapping ActorID=value.ActorID
	// @Mapping ResourceID=value.ResourceID
	// @Mapping Operation=value.Operation
	// @Mapping OccurredAt=value.OccurredAt
	// @Mapping CorrelationID=value.CorrelationID
	ToInput(value entity.ProjectActivity) dto.Input
}
