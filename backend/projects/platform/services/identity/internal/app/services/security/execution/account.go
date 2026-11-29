package execution

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
)

// AccountOperation is used only after a stored account and the operation's
// credential/proof have been verified. The tenant is never request input.
// Anonymous failed-login auditing uses an internal system principal, not the
// account as an authenticated user.
func AccountOperation(ctx context.Context, tenantID *string, capability string) (context.Context, error) {
	if ctx == nil || ctx.Err() != nil {
		return nil, scope.ErrDenied
	}
	target := scope.Target{Level: scope.Platform}
	// Preserve an already authenticated exact tenant execution. Never
	// exchange a verified project or tenant grant for a broader one.
	if current, ok := scope.From(ctx); ok && current.Target.Level != scope.Platform {
		if scope.ValidateExecution(current) != nil || tenantID == nil ||
			current.Target.Level != scope.Tenant || current.Target.TenantID != *tenantID ||
			utils.ValidateUUID(current.Target.ProjectID) != nil {
			return nil, scope.ErrDenied
		}
		return ctx, nil
	}
	if tenantID != nil {
		state, err := session.ResolveTenantState(ctx, *tenantID)
		if err != nil || utils.ValidateUUID(state.ProjectID) != nil {
			return nil, scope.ErrDenied
		}
		target = scope.Target{Level: scope.Tenant, ProjectID: state.ProjectID, TenantID: *tenantID}
	}
	return scope.WithVerifiedExecution(ctx, scope.Execution{
		Target: target, Capability: capability,
		PrincipalType: scope.System, PrincipalID: "identity.authentication",
	})
}
