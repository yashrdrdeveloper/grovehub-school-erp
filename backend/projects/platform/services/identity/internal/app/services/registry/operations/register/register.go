package register

import (
	"context"

	"grovehub/services/identity/internal/app/services/registry"
)

// Operation registers only code-owned capability definitions.
type Operation interface {
	Execute(ctx context.Context, request registry.Request) (registry.Result, error)
}
