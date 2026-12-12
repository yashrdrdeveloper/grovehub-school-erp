// Package search owns the Person Search use case.
package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	definitions "grovehub/services/foundation/internal/app/constants/error"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	searchflow "grovehub/services/foundation/internal/app/services/person/operations/search/flows"
	searchstrategies "grovehub/services/foundation/internal/app/services/person/operations/search/strategies"
)

type SearchOperation struct {
	strategy searchstrategies.SearchStrategy
}

func New(strategy searchstrategies.SearchStrategy) *SearchOperation {
	return &SearchOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (service *SearchOperation) Search(ctx context.Context, request persondto.SearchPersonsRequest) (coresearch.Result[persondto.Person], error) {
	if utils.IsNull(service) || utils.IsNull(service.strategy) {
		return coresearch.Result[persondto.Person]{}, coreerrors.NewError(definitions.PersonSearchFailed)
	}
	result, _, err := corepipeline.RunService(ctx, &searchflow.Search{Request: request},
		service.strategy.Prepare,
		service.strategy.Query,
		service.strategy.Hydrate,
	)
	return result, err
}
