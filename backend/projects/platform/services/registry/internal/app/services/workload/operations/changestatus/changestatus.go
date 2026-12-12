package changestatus

import (
	"context"
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
)

type ChangeStatusOperation interface {
	ChangeStatus(ctx context.Context, workloadID string, input dto.StatusInput) (entity.Workload, error)
}
