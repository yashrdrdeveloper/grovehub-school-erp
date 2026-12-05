package register

import (
	"context"

	repo "grovehub/services/identity/internal/app/repository/registry"
	"grovehub/services/identity/internal/app/services/registry"
)

// Operation registers only code-owned capability definitions.
type Operation interface {
	Execute(ctx context.Context, request registry.Request) (repo.Result, error)
}
