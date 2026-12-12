package impl

import (
	"context"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	client "grovehub/services/registry/client/authorization"
	"grovehub/services/registry/internal/app/services/authorization/readmodel"
	validationhelpers "grovehub/services/registry/internal/app/validators/helpers"
)

type TenantStateOperation struct{ readmodel readmodel.Reader }

func New(model readmodel.Reader) *TenantStateOperation {
	return &TenantStateOperation{readmodel: model}
}
func (operation *TenantStateOperation) TenantState(ctx context.Context, projectID, tenantID string) (client.TenantState, error) {
	if utils.IsNull(ctx) || ctx.Err() != nil || utils.IsNull(operation) || utils.IsNull(operation.readmodel) || validationhelpers.ValidateID(projectID) != nil || validationhelpers.ValidateID(tenantID) != nil {
		return client.TenantState{}, scope.ErrDenied
	}
	value, err := operation.readmodel.TenantState(ctx, projectID, tenantID)
	if err != nil || value.SessionGeneration < 1 {
		return client.TenantState{}, scope.ErrDenied
	}
	return value, nil
}
