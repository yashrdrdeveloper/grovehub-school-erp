package read

import (
	"context"

	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/identity/internal/app/dto/role"
)

type Operation interface {
	Get(ctx context.Context, roleID string) (dto.Detail, error)
	Search(ctx context.Context, request coresearch.Request) (coresearch.Result[dto.Detail], error)
}
