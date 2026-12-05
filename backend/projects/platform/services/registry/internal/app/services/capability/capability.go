package capability

import (
	"context"

	dto "grovehub/services/registry/internal/app/dto/capability"
)

type Service interface {
	Register(context.Context, dto.RegisterInput) (int, error)
}
