package impl

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	health "grovehub/services/infrastructure/internal/app/services/messaging/operations/health"
	"grovehub/services/infrastructure/internal/app/services/messaging/operations/health/strategies"
)

type HealthOperation struct{ strategy strategies.Strategy }

func New(strategy strategies.Strategy) health.HealthOperation {
	return &HealthOperation{strategy: strategy}
}
func (operation *HealthOperation) Health(ctx context.Context) error {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return coreerrors.NewError(errorcode.MessagingProviderUnavailable)
	}
	return operation.strategy.Execute(ctx)
}
