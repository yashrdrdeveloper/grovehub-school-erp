package helpers

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
)

// TenantProject resolves the event owner from an already verified execution.
// The domain tenant must agree with the authorized resource target.
func TenantProject(ctx context.Context, tenantID string) (string, error) {
	if ctx == nil || ctx.Err() != nil {
		return "", scope.ErrDenied
	}
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil ||
		execution.Target.Level != scope.Tenant ||
		execution.Target.TenantID != tenantID ||
		utils.ValidateUUID(execution.Target.ProjectID) != nil {
		return "", scope.ErrDenied
	}
	return execution.Target.ProjectID, nil
}
