package person

import (
	"context"

	coresearch "grovehub/libs/core/search"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

// @Client personClient
type Client interface {
	// @RequestLine POST /restricted/persons
	CreatePerson(ctx context.Context, request persondto.CreatePersonRequest) (persondto.Person, bool, error)
	// @RequestLine POST /restricted/persons/resolve
	ResolvePerson(ctx context.Context, request persondto.ResolvePersonRequest) (persondto.Person, error)
	// @RequestLine GET /restricted/persons/{gid}
	GetPersonByGID(ctx context.Context, request persondto.GetPersonByGIDRequest) (persondto.Person, error)
	// @RequestLine PATCH /restricted/persons/{gid}
	UpdatePerson(ctx context.Context, request persondto.UpdatePersonRequest) (persondto.Person, error)
	// @RequestLine POST /restricted/persons/search
	SearchPersons(ctx context.Context, request persondto.SearchPersonsRequest) (coresearch.Result[persondto.Person], error)
	// @RequestLine PATCH /restricted/persons/{gid}/deactivate
	DeactivatePerson(ctx context.Context, request persondto.DeactivatePersonRequest) (persondto.Person, error)
}
