package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	errorcode "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	"grovehub/services/audit/internal/app/services/projectactivity/operations/search/flows"
	"grovehub/services/audit/internal/app/services/projectactivity/operations/search/strategies"
)

type SearchOperation struct {
	strategy strategies.SearchStrategy
}

func New(strategy strategies.SearchStrategy) *SearchOperation {
	return &SearchOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *SearchOperation) Search(ctx context.Context, projectID string, input dto.SearchInput) (dto.SearchPage, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return dto.SearchPage{}, coreerrors.NewError(errorcode.ProjectActivityUnavailable)
	}
	result, _, err := corepipeline.RunService(ctx, &flows.Search{ProjectID: projectID, Request: input},
		operation.strategy.Authorize,
		operation.strategy.Prepare,
		operation.strategy.Query,
		operation.strategy.MapResponse,
	)
	return result, err
}
