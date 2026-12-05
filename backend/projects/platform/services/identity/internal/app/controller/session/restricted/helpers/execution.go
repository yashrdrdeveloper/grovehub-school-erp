package helpers

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/controller/constants"
)

// RequireExecution accepts only the authenticated owning project workload.
func RequireExecution(ctx context.Context) (scope.Execution, error) {
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil ||
		utils.IsNotEqual(execution.Target.Level, scope.Project) ||
		utils.IsNotEqual(execution.Capability, constants.SessionResolve) ||
		utils.IsNotEqual(execution.PrincipalType, scope.Workload) ||
		utils.IsNotEqual(execution.CallerProjectID, execution.Target.ProjectID) {
		return scope.Execution{}, scope.ErrDenied
	}
	return execution, nil
}

// ValidateActor binds the verified access principal to the project execution.
func ValidateActor(ctx context.Context, actor session.Principal, execution scope.Execution) error {
	if utils.IsNotEqual(actor.ProjectID, execution.Target.ProjectID) ||
		utils.ValidateUUID(actor.TenantID) != nil || utils.IsEmpty(actor.AccountID) ||
		utils.IsEmpty(actor.SessionID) || actor.SessionGeneration < 1 || ctx.Err() != nil {
		return scope.ErrDenied
	}
	return nil
}
