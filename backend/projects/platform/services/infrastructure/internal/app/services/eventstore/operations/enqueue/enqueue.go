package enqueue

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
	"grovehub/services/infrastructure/internal/app/services/eventstore/operations/enqueue/flows"
	"grovehub/services/infrastructure/internal/app/services/eventstore/operations/enqueue/strategies"
)

type EnqueueOperation struct{ strategy strategies.EnqueueStrategy }

func New(strategy strategies.EnqueueStrategy) *EnqueueOperation {
	return &EnqueueOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *EnqueueOperation) Enqueue(ctx context.Context, event dto.Event) error {
	flow := flows.Enqueue{Event: event}
	_, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Validate, operation.strategy.Bind, operation.strategy.Map, operation.strategy.Persist)
	return err
}
