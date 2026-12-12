// Package search defines the tenant-scoped Account Search operation contract.
package search

import (
	"context"
	coresearch "grovehub/libs/core/search"
	accountdto "grovehub/services/identity/internal/app/dto/account"
)

type Operation interface {
	Execute(context.Context, coresearch.Request) (coresearch.Result[accountdto.Account], error)
}
