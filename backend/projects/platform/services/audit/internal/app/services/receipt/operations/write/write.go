package write

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	"grovehub/libs/platform/scope"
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
	_, _, err := corepipeline.RunService(ctx, &flows.Write{Target: target, Request: input},
		operation.strategy.Authorize,
		operation.strategy.Prepare,
		operation.strategy.Persist,
	)
	return err
}
