// Package personprofile defines the read-only membership projection contract.
package personprofile

import (
	"context"

	foundation "grovehub/services/identity/internal/app/accessor/foundation"
	dto "grovehub/services/identity/internal/app/dto/account"
)

type AccountReader interface {
	Get(context.Context, string) (dto.Account, error)
}
type PersonReader interface {
	GetPersonByGID(context.Context, foundation.GetPersonByGIDRequest) (foundation.Person, error)
}
type Policy interface {
	Authorize(context.Context, string) error
}

// Operation resolves the person linked to a tenant-scoped account.
type Operation interface {
	Execute(ctx context.Context, id string) (dto.PersonProfile, error)
}
