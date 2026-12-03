package search

import (
	"context"

	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/identity/internal/app/dto/approval"
)

type Operation interface {
	Execute(ctx context.Context, request coresearch.Request, inbox bool) (coresearch.Result[dto.Summary], error)
}
