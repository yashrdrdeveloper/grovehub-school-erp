package impl

import (
	"context"
	"grovehub/libs/core/utils"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	disconnectcontract "grovehub/services/integration/internal/app/services/connection/operations/disconnect"
	"grovehub/services/integration/internal/app/services/connection/operations/disconnect/strategies"
)

type DisconnectOperation struct{ strategy strategies.Strategy }

func New(strategy strategies.Strategy) disconnectcontract.DisconnectOperation {
	return &DisconnectOperation{strategy: strategy}
}

func (operation *DisconnectOperation) Disconnect(ctx context.Context, tenantID, id string) (connectiondto.Connection, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return connectiondto.Connection{}, providerhelpers.ErrProviderUnavailable
	}
	return operation.strategy.Execute(ctx, tenantID, id)
}
