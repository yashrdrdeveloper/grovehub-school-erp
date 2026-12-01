package helpers

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	definitions "grovehub/services/audit/internal/app/constants/error"
)

func Authorize(ctx context.Context, target scope.Target, permission string) (scope.Execution, error) {
	if ctx == nil || ctx.Err() != nil || target.Level != scope.Tenant ||
		utils.IsInvalidUUID(target.ProjectID) || utils.IsInvalidUUID(target.TenantID) {
		return scope.Execution{}, coreerrors.NewError(definitions.ReceiptDenied)
	}
	execution, err := scope.Require(ctx, target, permission)
	if err != nil || execution.PrincipalType != scope.Workload || scope.ValidateExecution(execution) != nil ||
		utils.IsInvalidUUID(execution.WorkloadID) {
		return scope.Execution{}, coreerrors.NewError(definitions.ReceiptDenied)
	}
	return execution, nil
}
