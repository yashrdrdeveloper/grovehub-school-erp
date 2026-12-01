package get

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/services/receipt/operations/get/flows"
	"grovehub/services/audit/internal/app/services/receipt/operations/get/strategies"
)

type GetOperation struct {
	strategy strategies.GetStrategy
}

func New(strategy strategies.GetStrategy) *GetOperation {
	return &GetOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *GetOperation) Get(ctx context.Context, target scope.Target, executionID string) (dto.Response, error) {
	result, _, err := corepipeline.RunService(ctx, &flows.Get{Target: target, ExecutionID: executionID},
		operation.strategy.Authorize,
		operation.strategy.Prepare,
		operation.strategy.Query,
		operation.strategy.MapResponse,
	)
	return result, err
}
