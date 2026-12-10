package projectcatalog

import (
	"context"

	"grovehub/services/identity/client/projectcatalog"
)

type Repository interface {
	Register(ctx context.Context, request projectcatalog.Request) (projectcatalog.Result, error)
}
