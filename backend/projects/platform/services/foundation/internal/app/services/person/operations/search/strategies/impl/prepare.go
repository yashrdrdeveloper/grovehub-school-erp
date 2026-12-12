package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	coreutils "grovehub/libs/core/utils"
	personerror "grovehub/services/foundation/internal/app/constants/error"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	searchflow "grovehub/services/foundation/internal/app/services/person/operations/search/flows"
)

func (strategy *Searcher) Prepare(ctx context.Context, state *searchflow.Search) corepipeline.Outcome[coresearch.Result[persondto.Person]] {
	if coreutils.IsNull(strategy) || coreutils.IsNull(strategy.validator) {
		return corepipeline.Fail[coresearch.Result[persondto.Person]](coreerrors.NewError(personerror.PersonSearchFailed))
	}
	query, cursor, err := strategy.validator.NormalizeSearch(state.Request.RequestBody)
	if err != nil {
		return corepipeline.Fail[coresearch.Result[persondto.Person]](err)
	}
	state.Query, state.Cursor = query, cursor
	return corepipeline.Next[coresearch.Result[persondto.Person]]()
}
