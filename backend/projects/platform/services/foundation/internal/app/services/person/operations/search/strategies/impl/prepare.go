package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	searchflow "grovehub/services/foundation/internal/app/services/person/operations/search/flows"
	validatorhelpers "grovehub/services/foundation/internal/app/validators/person/helpers"
)

func (strategy *Searcher) Prepare(ctx context.Context, state *searchflow.Search) corepipeline.Outcome[coresearch.Result[persondto.Person]] {
	query, cursor, err := validatorhelpers.NormalizePersonSearchRequest(state.Request.RequestBody)
	if err != nil {
		return corepipeline.Fail[coresearch.Result[persondto.Person]](err)
	}
	state.Query, state.Cursor = query, cursor
	return corepipeline.Next[coresearch.Result[persondto.Person]]()
}
