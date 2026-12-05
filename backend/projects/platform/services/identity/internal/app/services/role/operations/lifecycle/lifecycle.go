package lifecycle

import (
	"context"

	"grovehub/services/identity/internal/app/repository/role"
)

// Operation is the lifecycle service contract.
type Operation interface {
	Execute(ctx context.Context, request role.Transition) (role.Detail, error)
}
