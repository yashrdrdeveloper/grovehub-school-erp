package impl

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	inframessaging "grovehub/services/infrastructure/client/messaging"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	consume "grovehub/services/infrastructure/internal/app/services/messaging/operations/consume"
	"grovehub/services/infrastructure/internal/app/services/messaging/operations/consume/strategies"
)

type ConsumeOperation struct{ strategy strategies.Strategy }

func New(strategy strategies.Strategy) consume.ConsumeOperation {
	return &ConsumeOperation{strategy: strategy}
}
func (operation *ConsumeOperation) Consume(ctx context.Context, topic string, handler inframessaging.Handler) error {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return coreerrors.NewError(errorcode.MessagingProviderUnavailable)
	}
	return operation.strategy.Execute(ctx, topic, handler)
}
