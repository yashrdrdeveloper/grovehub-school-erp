package impl

import (
	"context"
	"grovehub/libs/core/utils"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	getcontract "grovehub/services/integration/internal/app/services/connection/operations/get"
	"grovehub/services/integration/internal/app/services/connection/operations/get/strategies"
)

type GetOperation struct{ strategy strategies.Strategy }

func New(strategy strategies.Strategy) getcontract.GetOperation {
	return &GetOperation{strategy: strategy}
}

func (operation *GetOperation) Get(ctx context.Context, tenantID, id string) (connectiondto.Connection, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return connectiondto.Connection{}, providerhelpers.ErrProviderUnavailable
	}
	return operation.strategy.Execute(ctx, tenantID, id)
}
