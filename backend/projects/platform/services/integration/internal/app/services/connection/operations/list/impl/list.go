package impl

import (
	"context"
	"grovehub/libs/core/utils"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	listcontract "grovehub/services/integration/internal/app/services/connection/operations/list"
	"grovehub/services/integration/internal/app/services/connection/operations/list/strategies"
)

type ListOperation struct{ strategy strategies.Strategy }

func New(strategy strategies.Strategy) listcontract.ListOperation {
	return &ListOperation{strategy: strategy}
}

func (operation *ListOperation) List(ctx context.Context, tenantID, ownerGID string) ([]connectiondto.Connection, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return nil, nil
	}
	return operation.strategy.Execute(ctx, tenantID, ownerGID)
}
