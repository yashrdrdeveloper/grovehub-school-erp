package update

import (
	"context"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

type UpdateOperation interface {
	Update(context.Context, persondto.UpdatePersonRequest) (persondto.Person, error)
}
