package impl

import (
	"time"

	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/mappers/projectactivity"
)

type ProjectActivityMapper struct{}

var _ projectactivity.ProjectActivityMapper = (*ProjectActivityMapper)(nil)

func NewProjectActivityMapper() projectactivity.ProjectActivityMapper {
	return &ProjectActivityMapper{}
}

func (mapper *ProjectActivityMapper) ToEntity(projectID, workloadID string, input dto.Input) entity.ProjectActivity {
	return entity.ProjectActivity{
		ProjectID:     projectID,
		WorkloadID:    workloadID,
		EventID:       input.EventID,
		ActorID:       input.ActorID,
		ResourceID:    input.ResourceID,
		Operation:     input.Operation,
		OccurredAt:    input.OccurredAt.UTC().Truncate(time.Microsecond),
		CorrelationID: input.CorrelationID,
	}
}

func (mapper *ProjectActivityMapper) ToResponse(value entity.ProjectActivity) dto.Response {
	return dto.Response{
		ProjectID:  value.ProjectID,
		WorkloadID: value.WorkloadID,
		Input:      mapper.ToInput(value),
	}
}
