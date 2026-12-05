// Package search defines the tenant-scoped Account Search contract.
package search

import (
	"context"

	coresearch "grovehub/libs/core/search"
	accountdto "grovehub/services/identity/internal/app/dto/account"
)

// Operation is the stable Account Search contract.
type Operation interface {
	Execute(ctx context.Context, request coresearch.Request) (coresearch.Result[accountdto.Account], error)
}
