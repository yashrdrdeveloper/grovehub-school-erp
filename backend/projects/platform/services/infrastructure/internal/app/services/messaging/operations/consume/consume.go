package consume

import (
	"context"
	inframessaging "grovehub/services/infrastructure/client/messaging"
	"grovehub/services/infrastructure/internal/app/services/messaging/operations/consume/strategies"
)

type ConsumeOperation struct{ strategy strategies.Strategy }

func New(strategy strategies.Strategy) *ConsumeOperation {
	return &ConsumeOperation{strategy: strategy}
}
func (operation *ConsumeOperation) Consume(ctx context.Context, topic string, handler inframessaging.Handler) error {
	return operation.strategy.Execute(ctx, topic, handler)
}
