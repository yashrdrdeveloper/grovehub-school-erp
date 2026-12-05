package replace

import (
	"context"

	"grovehub/services/identity/internal/app/repository/accountrole"
)

// Operation is the replace service contract.
type Operation interface {
	Execute(ctx context.Context, request accountrole.Replacement) (accountrole.Assignment, error)
}
