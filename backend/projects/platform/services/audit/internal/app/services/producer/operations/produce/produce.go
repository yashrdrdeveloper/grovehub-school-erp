package produce

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	client "grovehub/services/audit/client/producer"
	"grovehub/services/audit/internal/app/services/producer/operations/produce/flows"
	"grovehub/services/audit/internal/app/services/producer/operations/produce/strategies"
)

type ProduceOperation struct {
	strategy strategies.ProduceStrategy
}

func New(strategy strategies.ProduceStrategy) *ProduceOperation {
	return &ProduceOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *ProduceOperation) Produce(ctx context.Context, event client.Event) error {
	_, _, err := corepipeline.RunService(ctx, &flows.Produce{Event: event},
		operation.strategy.Prepare,
		operation.strategy.Project,
		operation.strategy.Authorize,
		operation.strategy.Enqueue,
	)
	return err
}
