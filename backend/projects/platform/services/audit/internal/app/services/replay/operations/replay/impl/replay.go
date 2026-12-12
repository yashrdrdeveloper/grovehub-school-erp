package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	errorcode "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/replay"
	"grovehub/services/audit/internal/app/services/replay/operations/replay/flows"
	"grovehub/services/audit/internal/app/services/replay/operations/replay/strategies"
)

type ReplayOperation struct {
	strategy strategies.ReplayStrategy
}

func New(strategy strategies.ReplayStrategy) *ReplayOperation {
	return &ReplayOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *ReplayOperation) Replay(ctx context.Context, input dto.Request) (dto.Result, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return dto.Result{}, coreerrors.NewError(errorcode.Internal)
	}
	result, _, err := corepipeline.RunService(ctx, &flows.Replay{Request: input},
		operation.strategy.Prepare,
		operation.strategy.Resolve,
		operation.strategy.Apply,
	)
	return result, err
}
