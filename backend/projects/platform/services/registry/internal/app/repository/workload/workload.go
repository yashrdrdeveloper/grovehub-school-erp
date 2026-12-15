package workload

import (
	"context"

	status "grovehub/services/registry/internal/app/constants/domain"
	"grovehub/services/registry/internal/app/entity"
)

// @Repository entity=Workload
type WorkloadRepository interface {
	Find(ctx context.Context, workloadID string) (entity.Workload, error)
	Create(ctx context.Context, value entity.Workload) (entity.Workload, error)
	ChangeStatus(ctx context.Context, workloadID string, expectedVersion int64, next status.Status) (entity.Workload, error)
}

// InitializationRepository provides the lock required by offline initialization.
type InitializationRepository interface {
	LockForInitialization(context.Context) (bool, error)
}
