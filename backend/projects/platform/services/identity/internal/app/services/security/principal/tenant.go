package principal

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
)

// RequireTenant enforces authenticated membership and exact delegated ownership.
// The caller must still enforce the operation's RBAC permission.
func RequireTenant(ctx context.Context) (Principal, error) {
	actor, err := Require(ctx)
	if err != nil {
		return Principal{}, err
	}
	if utils.IsEmpty(actor.TenantID) {
		return Principal{}, ErrTenantForbidden
	}
	if execution, ok := scope.From(ctx); ok {
		if scope.ValidateExecution(execution) != nil || utils.IsNotEqual(execution.Target.Level, scope.Tenant) ||
			utils.IsNotEqual(execution.PrincipalType, scope.User) || utils.IsNotEqual(execution.Target.ProjectID, actor.ProjectID) ||
			utils.IsNotEqual(execution.Target.TenantID, actor.TenantID) || utils.IsNotEqual(execution.PrincipalID, actor.AccountID) ||
			utils.IsNotEqual(execution.SessionID, actor.SessionID) || utils.IsNotEqual(execution.CallerProjectID, actor.ProjectID) {
			return Principal{}, ErrTenantForbidden
		}
	}
	return actor, nil
}
