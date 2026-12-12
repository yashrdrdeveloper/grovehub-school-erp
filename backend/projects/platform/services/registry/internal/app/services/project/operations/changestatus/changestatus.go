package changestatus

import (
	"context"
	dto "grovehub/services/registry/internal/app/dto/project"
	"grovehub/services/registry/internal/app/entity"
)

type ChangeStatusOperation interface {
	ChangeStatus(ctx context.Context, projectID string, input dto.StatusInput) (entity.Project, error)
}
