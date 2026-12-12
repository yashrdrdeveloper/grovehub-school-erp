package resolve

import (
	"context"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

type ResolveOperation interface {
	Resolve(context.Context, persondto.ResolvePersonRequest) (persondto.Person, error)
}
