package person

import (
	"context"

	coresearch "grovehub/libs/core/search"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

// PersonService is internal to Foundation. Create and Update receive canonical
// DTOs from the owning controller's annotation and custom validation pipeline.
// External callers must use client/person, which traverses that same pipeline.
// Search owns query preparation through the injected validator before repository access.
type PersonService interface {
	Create(ctx context.Context, request persondto.CreatePersonRequest) (persondto.Person, bool, error)
	Resolve(ctx context.Context, request persondto.ResolvePersonRequest) (persondto.Person, error)
	GetByGID(ctx context.Context, request persondto.GetPersonByGIDRequest) (persondto.Person, error)
	Update(ctx context.Context, request persondto.UpdatePersonRequest) (persondto.Person, error)
	Search(ctx context.Context, request persondto.SearchPersonsRequest) (coresearch.Result[persondto.Person], error)
	Deactivate(ctx context.Context, request persondto.DeactivatePersonRequest) (persondto.Person, error)
}
