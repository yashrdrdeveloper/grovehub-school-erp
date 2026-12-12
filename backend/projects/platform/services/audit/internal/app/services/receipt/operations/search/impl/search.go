package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	errorcode "grovehub/services/audit/internal/app/constants/error"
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
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return dto.SearchPage{}, coreerrors.NewError(errorcode.ReceiptUnavailable)
	}
	result, _, err := corepipeline.RunService(ctx, &flows.Search{Target: target, Request: input},
		operation.strategy.Authorize,
		operation.strategy.Prepare,
		operation.strategy.Query,
		operation.strategy.MapResponse,
	)
	return result, err
}
