package getbygid

import (
	"context"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

type GetByGIDOperation interface {
	GetByGID(context.Context, persondto.GetPersonByGIDRequest) (persondto.Person, error)
}
