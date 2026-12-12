package registerkey

import (
	"context"
	dto "grovehub/services/registry/internal/app/dto/workload"
)

type RegisterKeyOperation interface {
	RegisterKey(ctx context.Context, workloadID string, input dto.KeyInput) error
}
