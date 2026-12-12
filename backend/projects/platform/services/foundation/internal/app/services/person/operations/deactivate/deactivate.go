package deactivate

import (
	"context"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

type DeactivateOperation interface {
	Deactivate(context.Context, persondto.DeactivatePersonRequest) (persondto.Person, error)
}
