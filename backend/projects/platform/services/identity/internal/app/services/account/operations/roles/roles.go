package roles

import (
	"context"

	accountdto "grovehub/services/identity/internal/app/dto/account"
)

// Operation is the roles service contract.
type Operation interface {
	Execute(ctx context.Context) ([]accountdto.Role, error)
}
