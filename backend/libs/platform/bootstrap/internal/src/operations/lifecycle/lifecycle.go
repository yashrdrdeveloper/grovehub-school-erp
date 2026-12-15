package lifecycle

import (
	"context"

	"grovehub/libs/platform/bootstrap/internal/src/contracts"
)

type Operation interface {
	BuildAll(context.Context, []contracts.Entry) ([]contracts.Runtime, error)
	CollectRoutes([]contracts.Runtime) (contracts.Routes, error)
	StartAll(context.Context, context.Context, []contracts.Runtime) error
	ReadyAll(context.Context, []contracts.Runtime) error
	CloseAll(context.Context, []contracts.Runtime) error
}
