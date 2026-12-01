package impl

import (
	"time"

	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/mappers/helpers"
	"grovehub/services/audit/internal/app/mappers/projectactivity"
)

type ProjectActivityMapper struct{}

var _ projectactivity.ProjectActivityMapper = (*ProjectActivityMapper)(nil)

func NewProjectActivityMapper() projectactivity.ProjectActivityMapper {
	return &ProjectActivityMapper{}
}

func (mapper *ProjectActivityMapper) ToEntity(projectID, workloadID string, input dto.Input) entity.ProjectActivity {
	return mapper.MapEntity(dto.EntityInput{
		ProjectID:  projectID,
		WorkloadID: workloadID,
		Input:      input,
	})
}

func (mapper *ProjectActivityMapper) ToResponse(value entity.ProjectActivity) dto.Response {
	return dto.Response{
		ProjectID:  value.ProjectID,
		WorkloadID: value.WorkloadID,
		Input:      mapper.ToInput(value),
	}
}

func (mapper *ProjectActivityMapper) normalizeOccurredAt(value time.Time) time.Time {
	return helpers.NormalizeOccurredAt(value)
}
