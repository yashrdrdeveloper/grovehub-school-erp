package impl

import (
	"context"
	"grovehub/libs/core/utils"
	providerhelpers "grovehub/services/integration/internal/app/adapters/helpers"
	mailcapability "grovehub/services/integration/internal/app/adapters/mail"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	watchcontract "grovehub/services/integration/internal/app/services/connection/operations/watch"
	"grovehub/services/integration/internal/app/services/connection/operations/watch/strategies"
)

type WatchOperation struct{ strategy strategies.Strategy }

func New(strategy strategies.Strategy) watchcontract.WatchOperation {
	return &WatchOperation{strategy: strategy}
}

func (operation *WatchOperation) Watch(ctx context.Context, tenantID, id string) (connectiondto.Watch, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return connectiondto.Watch{}, providerhelpers.ErrProviderUnavailable
	}
	return operation.strategy.Watch(ctx, tenantID, id)
}

func (operation *WatchOperation) ProcessPush(ctx context.Context, notification mailcapability.PushNotification) error {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return providerhelpers.ErrProviderUnavailable
	}
	return operation.strategy.ProcessPush(ctx, notification)
}

func (operation *WatchOperation) RenewExpiring(ctx context.Context) error {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return providerhelpers.ErrProviderUnavailable
	}
	return operation.strategy.RenewExpiring(ctx)
}
