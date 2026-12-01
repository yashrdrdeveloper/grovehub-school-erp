package search

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/services/receipt/operations/search/flows"
	"grovehub/services/audit/internal/app/services/receipt/operations/search/strategies"
)

type SearchOperation struct {
	strategy strategies.SearchStrategy
}

func New(strategy strategies.SearchStrategy) *SearchOperation {
	return &SearchOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *SearchOperation) Search(ctx context.Context, target scope.Target, input dto.SearchInput) (dto.SearchPage, error) {
	result, _, err := corepipeline.RunService(ctx, &flows.Search{Target: target, Request: input},
		operation.strategy.Authorize,
		operation.strategy.Prepare,
		operation.strategy.Query,
		operation.strategy.MapResponse,
	)
	return result, err
}
