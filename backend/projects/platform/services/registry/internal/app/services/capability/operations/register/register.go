package register

import (
	"context"
	dto "grovehub/services/registry/internal/app/dto/capability"
)

type RegisterOperation interface {
	Register(ctx context.Context, input dto.RegisterInput) (int, error)
}
