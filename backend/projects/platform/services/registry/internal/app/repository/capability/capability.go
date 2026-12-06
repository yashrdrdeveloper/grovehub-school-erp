package capability

import (
	"context"

	"grovehub/services/registry/internal/app/entity"
)

type Repository interface {
	Register(context.Context, []entity.Capability) (int, error)
	RegisterBootstrap(context.Context, []entity.Capability) (int, error)
}
