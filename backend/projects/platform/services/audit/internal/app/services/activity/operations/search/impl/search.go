package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	errorcode "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/activity"
	"grovehub/services/audit/internal/app/services/activity/operations/search/flows"
	"grovehub/services/audit/internal/app/services/activity/operations/search/strategies"
)

type SearchOperation struct {
	strategy strategies.SearchStrategy
}

func New(strategy strategies.SearchStrategy) *SearchOperation {
	return &SearchOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *SearchOperation) Search(ctx context.Context, input dto.Search) (dto.Page, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return dto.Page{}, coreerrors.NewError(errorcode.Internal)
	}
	result, _, err := corepipeline.RunService(ctx, &flows.Search{Request: input},
		operation.strategy.Authorize,
		operation.strategy.Prepare,
		operation.strategy.Query,
		operation.strategy.MapResponse,
	)
	return result, err
}
