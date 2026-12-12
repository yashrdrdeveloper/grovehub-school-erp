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
	searchhelpers "grovehub/services/foundation/internal/app/services/person/operations/search/helpers"
)

func (strategy *Searcher) Hydrate(ctx context.Context, state *searchflow.Search) corepipeline.Outcome[coresearch.Result[persondto.Person]] {
	if coreutils.IsNull(strategy) || coreutils.IsNull(strategy.contacts) || coreutils.IsNull(strategy.mapper) {
		return corepipeline.Fail[coresearch.Result[persondto.Person]](coreerrors.NewError(personerror.PersonSearchFailed))
	}
	gids := make([]string, 0, len(state.Result.Items))
	for _, person := range state.Result.Items {
		gids = append(gids, person.GID)
	}
	contactsByGID, err := strategy.contacts.FindByPersonGIDs(ctx, gids)
	if err != nil {
		return corepipeline.Fail[coresearch.Result[persondto.Person]](coreerrors.Wrap(personerror.PersonSearchFailed, err))
	}
	items := make([]persondto.Person, 0, len(state.Result.Items))
	for _, person := range state.Result.Items {
		items = append(items, strategy.mapper.ToPersonResponse(person, contactsByGID[person.GID]))
	}
	nextCursor, err := searchhelpers.BuildNextCursor(state.Result, state.Query, state.Cursor)
	if err != nil {
		return corepipeline.Fail[coresearch.Result[persondto.Person]](coreerrors.Wrap(personerror.PersonSearchFailed, err))
	}
	pageInfo := coresearch.NewPageResponse(state.Query, state.Result)
	pageInfo.Rows = state.Query.Limit
	pageInfo.NextCursor = nextCursor
	return corepipeline.Return(coresearch.Result[persondto.Person]{
		Items:    items,
		PageInfo: pageInfo,
	}, false)
}
