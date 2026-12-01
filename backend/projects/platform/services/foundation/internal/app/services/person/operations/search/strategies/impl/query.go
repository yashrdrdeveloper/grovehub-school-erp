package impl

import (
	"context"
	"errors"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	searchflow "grovehub/services/foundation/internal/app/services/person/operations/search/flows"
)

func (strategy *Searcher) Query(ctx context.Context, state *searchflow.Search) corepipeline.Outcome[coresearch.Result[persondto.Person]] {
	result, err := strategy.persons.Search(ctx, state.Query)
	if errors.Is(err, coresearch.ErrInvalidQuery) {
		return corepipeline.Fail[coresearch.Result[persondto.Person]](coreerrors.NewError(personerror.InvalidPersonSearch))
	}
	if err != nil {
		return corepipeline.Fail[coresearch.Result[persondto.Person]](coreerrors.Wrap(personerror.PersonSearchFailed, err))
	}
	state.Result = result
	return corepipeline.Next[coresearch.Result[persondto.Person]]()
}
