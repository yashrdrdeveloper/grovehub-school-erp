package catalog

import (
	"context"

	dto "grovehub/services/identity/internal/app/dto/capability"
)

type Operation interface {
	Execute(ctx context.Context) (dto.Catalog, error)
}
