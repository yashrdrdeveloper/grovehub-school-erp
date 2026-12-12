package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	errorcode "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/services/audit/internal/app/services/receipt/operations/write/flows"
	"grovehub/services/audit/internal/app/services/receipt/operations/write/strategies"
)

type WriteOperation struct {
	strategy strategies.WriteStrategy
}

func New(strategy strategies.WriteStrategy) *WriteOperation {
	return &WriteOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *WriteOperation) Write(ctx context.Context, target scope.Target, input dto.Input) error {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return coreerrors.NewError(errorcode.ReceiptUnavailable)
	}
	_, _, err := corepipeline.RunService(ctx, &flows.Write{Target: target, Request: input},
		operation.strategy.Authorize,
		operation.strategy.Prepare,
		operation.strategy.Persist,
	)
	return err
}
