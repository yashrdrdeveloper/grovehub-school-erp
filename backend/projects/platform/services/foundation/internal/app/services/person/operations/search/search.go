package search

import (
	"context"
	coresearch "grovehub/libs/core/search"
	persondto "grovehub/services/foundation/internal/app/dto/person"
)

type SearchOperation interface {
	Search(context.Context, persondto.SearchPersonsRequest) (coresearch.Result[persondto.Person], error)
}
