package creategrant

import (
	"context"
	dto "grovehub/services/registry/internal/app/dto/workload"
)

type CreateGrantOperation interface {
	CreateGrant(ctx context.Context, workloadID string, input dto.GrantInput) (string, error)
}
