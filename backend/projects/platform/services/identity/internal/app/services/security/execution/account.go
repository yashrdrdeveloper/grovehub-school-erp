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
	// exchange a verified tenant grant for a broader one. A project-scoped
	// authentication request may emit only its explicitly allowed internal side effects.
	if current, ok := scope.From(ctx); ok && current.Target.Level != scope.Platform {
		if scope.ValidateExecution(current) != nil || tenantID == nil ||
			utils.ValidateUUID(current.Target.ProjectID) != nil {
			return nil, scope.ErrDenied
		}
		if current.Target.Level == scope.Tenant {
			if current.Target.TenantID != *tenantID {
				return nil, scope.ErrDenied
			}
			return ctx, nil
		}
		if current.Target.Level != scope.Project || current.PrincipalType != scope.Workload ||
			current.CallerProjectID != current.Target.ProjectID || !authenticationSideEffect(current.Capability, capability) {
			return nil, scope.ErrDenied
		}
		// ResolveTenantState enforces same-project ownership. The result
		// below is an internal system event, never an external user grant.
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

func authenticationSideEffect(source, effect string) bool {
	switch source {
	case "identity.auth.login":
		return effect == "identity.authentication.audit" || effect == "identity.authentication.rejected-login"
	case "identity.auth.reset":
		return effect == "identity.authentication.audit"
	case "identity.auth.setup":
		return effect == "identity.account.setup"
	default:
		return false
	}
}
