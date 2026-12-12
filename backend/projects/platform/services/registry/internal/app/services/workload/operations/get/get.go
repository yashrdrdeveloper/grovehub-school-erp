package get

import (
	"context"
	"grovehub/services/registry/internal/app/entity"
)

type GetOperation interface {
	Get(ctx context.Context, workloadID string) (entity.Workload, error)
}
