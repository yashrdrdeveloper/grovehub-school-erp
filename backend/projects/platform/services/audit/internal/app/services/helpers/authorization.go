package helpers

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
)

// AuthorizeWorkload verifies the context-bound execution against the exact
// resource scope and capability. It is not a credential verifier.
func AuthorizeWorkload(ctx context.Context, target scope.Target, level scope.Level, permission string, denied coreerrors.Definition) (scope.Execution, error) {
	if utils.IsNull(ctx) || ctx.Err() != nil || target.Level != level ||
		utils.IsInvalidUUID(target.ProjectID) || scope.ValidateTarget(target) != nil ||
		(level == scope.Tenant && utils.IsInvalidUUID(target.TenantID)) {
		return scope.Execution{}, coreerrors.NewError(denied)
	}
	execution, err := scope.Require(ctx, target, permission)
	if err != nil || execution.PrincipalType != scope.Workload ||
		scope.ValidateExecution(execution) != nil || utils.IsInvalidUUID(execution.WorkloadID) {
		return scope.Execution{}, coreerrors.NewError(denied)
	}
	return execution, nil
}
