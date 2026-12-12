package create

import (
	"context"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

type CreateOperation interface {
	Create(context.Context, persondto.CreatePersonRequest) (persondto.Person, bool, error)
}
