package ownership

import (
	"context"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	authorizationconstants "grovehub/services/integration/internal/app/constants/authorization"
)

// Check resolves the immutable Registry ownership for scoped operations.
// Unscoped local workers retain their existing service-level lifecycle guard.
// Only the OAuth callback may resolve a tenant within its verified project.
func Check(ctx context.Context, tenantID string, allowCallback bool) error {
	if ctx == nil || ctx.Err() != nil || tenantID == "" {
		return scope.ErrDenied
	}
	execution, scoped := scope.From(ctx)
	actor, authenticated := session.PrincipalFrom(ctx)
	if authenticated && actor.TenantID != tenantID {
		return scope.ErrDenied
	}
	if !scoped && (!authenticated || actor.ProjectID == "") {
		return nil
	}
	if scoped {
		if scope.ValidateExecution(execution) != nil {
			return scope.ErrDenied
		}
		switch execution.Target.Level {
		case scope.Tenant:
			if execution.Target.TenantID != tenantID {
				return scope.ErrDenied
			}
		case scope.Project:
			if !allowCallback || execution.Capability != authorizationconstants.OAuthCallbackCapability ||
				execution.PrincipalType != scope.Workload || execution.CallerProjectID != execution.Target.ProjectID {
				return scope.ErrDenied
			}
		default:
			return scope.ErrDenied
		}
	}
	state, err := session.ResolveTenantState(ctx, tenantID)
	if err != nil || !state.Active || (authenticated && actor.ProjectID != "" && actor.ProjectID != state.ProjectID) ||
		(authenticated && actor.SessionGeneration != state.Generation) {
		return scope.ErrDenied
	}
	return nil
}
