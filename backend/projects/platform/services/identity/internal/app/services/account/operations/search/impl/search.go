package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/account/operations/search"
	"grovehub/services/identity/internal/app/services/account/operations/search/flows"
	strategies "grovehub/services/identity/internal/app/services/account/operations/search/strategies"
	"grovehub/services/identity/internal/app/services/authorization"
)

type SearchOperation struct {
	strategy strategies.SearchStrategy
}

var _ search.Operation = (*SearchOperation)(nil)

func New(strategy strategies.SearchStrategy) search.Operation {
	return &SearchOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *SearchOperation) Execute(ctx context.Context, request coresearch.Request) (coresearch.Result[accountdto.Account], error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return coresearch.Result[accountdto.Account]{}, authorization.ErrUnavailable
	}
	result, _, err := corepipeline.RunService(ctx, &flows.Search{Request: request},
		operation.strategy.Prepare,
		operation.strategy.Query,
		operation.strategy.Hydrate,
	)
	return result, err
}
