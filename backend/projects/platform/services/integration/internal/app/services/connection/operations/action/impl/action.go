package impl

import (
	"context"
	"encoding/json"
	"grovehub/libs/core/utils"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	actioncontract "grovehub/services/integration/internal/app/services/connection/operations/action"
	"grovehub/services/integration/internal/app/services/connection/operations/action/strategies"
)

type ActionOperation struct{ strategy strategies.Strategy }

func New(strategy strategies.Strategy) actioncontract.ActionOperation {
	return &ActionOperation{strategy: strategy}
}

func (operation *ActionOperation) ExecuteAction(ctx context.Context, tenantID, connectionID string, action providerdto.Action, input json.RawMessage) (any, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return nil, providerhelpers.ErrProviderUnavailable
	}
	return operation.strategy.ExecuteAction(ctx, tenantID, connectionID, action, input)
}

func (operation *ActionOperation) ExecuteSystemMail(ctx context.Context, tenantID string, input json.RawMessage) (any, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return nil, providerhelpers.ErrProviderUnavailable
	}
	return operation.strategy.ExecuteSystemMail(ctx, tenantID, input)
}

func (operation *ActionOperation) ConfigureSystemMailSender(ctx context.Context, tenantID string, connectionID string) error {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return providerhelpers.ErrProviderUnavailable
	}
	return operation.strategy.ConfigureSystemMailSender(ctx, tenantID, connectionID)
}
