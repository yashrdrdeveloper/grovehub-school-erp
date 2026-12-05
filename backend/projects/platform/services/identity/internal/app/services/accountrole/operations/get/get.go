package get

import (
	"context"

	repo "grovehub/services/identity/internal/app/repository/accountrole"
)

// Operation is the tenant-scoped account-role read contract.
type Operation interface {
	Execute(ctx context.Context, accountID string) (repo.Assignment, error)
}
