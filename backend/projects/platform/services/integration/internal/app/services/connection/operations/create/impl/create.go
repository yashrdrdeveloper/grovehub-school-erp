package impl

import (
	"context"
	"grovehub/libs/core/utils"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	createcontract "grovehub/services/integration/internal/app/services/connection/operations/create"
	"grovehub/services/integration/internal/app/services/connection/operations/create/strategies"
)

type CreateOperation struct{ strategy strategies.Strategy }

func New(strategy strategies.Strategy) createcontract.CreateOperation {
	return &CreateOperation{strategy: strategy}
}

func (operation *CreateOperation) Create(ctx context.Context, tenantID string, input connectiondto.CreateConnection) (connectiondto.Connection, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return connectiondto.Connection{}, providerhelpers.ErrProviderUnavailable
	}
	return operation.strategy.Execute(ctx, tenantID, input)
}
