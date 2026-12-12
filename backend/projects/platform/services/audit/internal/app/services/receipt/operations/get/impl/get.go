package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	errorcode "grovehub/services/audit/internal/app/constants/error"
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
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return dto.Response{}, coreerrors.NewError(errorcode.ReceiptUnavailable)
	}
	result, _, err := corepipeline.RunService(ctx, &flows.Get{Target: target, ExecutionID: executionID},
		operation.strategy.Authorize,
		operation.strategy.Prepare,
		operation.strategy.Query,
		operation.strategy.MapResponse,
	)
	return result, err
}
