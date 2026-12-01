package protected

import (
	"context"

	dto "grovehub/services/identity/internal/app/dto/account"
)

// RoleCatalog and PersonProfileReader are the controller's read capabilities.
type RoleCatalog interface {
	Execute(context.Context) ([]dto.Role, error)
}

type PersonProfileReader interface {
	Execute(context.Context, string) (dto.PersonProfile, error)
}
