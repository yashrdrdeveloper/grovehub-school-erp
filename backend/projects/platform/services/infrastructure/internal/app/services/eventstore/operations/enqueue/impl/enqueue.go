package impl

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
	enqueue "grovehub/services/infrastructure/internal/app/services/eventstore/operations/enqueue"
	"grovehub/services/infrastructure/internal/app/services/eventstore/operations/enqueue/flows"
	"grovehub/services/infrastructure/internal/app/services/eventstore/operations/enqueue/strategies"
)

type EnqueueOperation struct{ strategy strategies.EnqueueStrategy }

func New(strategy strategies.EnqueueStrategy) enqueue.EnqueueOperation {
	return &EnqueueOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *EnqueueOperation) Enqueue(ctx context.Context, event dto.Event) error {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return errorcode.ErrInvalidStore
	}
	flow := flows.Enqueue{Event: event}
	_, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Validate, operation.strategy.Bind, operation.strategy.Map, operation.strategy.Persist)
	return err
}
