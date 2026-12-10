package read

import (
	"context"
	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/identity/internal/app/dto/approval"
)

// Operation exposes authorization-filtered approval reads.
type Operation interface {
	History(context.Context, coresearch.Request) (coresearch.Result[dto.Summary], error)
	Inbox(context.Context, coresearch.Request) (coresearch.Result[dto.Summary], error)
	PendingCount(context.Context) (int64, error)
	Detail(context.Context, string) (dto.Detail, error)
}
