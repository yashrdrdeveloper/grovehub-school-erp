package impl

import (
	"context"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	integrationrepository "grovehub/services/integration/internal/app/repository/connection"
)

// checkOwner resolves the immutable Registry ownership for scoped operations.
// Unscoped local workers retain their existing service-level lifecycle guard.
// Only the OAuth callback may resolve a tenant within its verified project.
func checkOwner(ctx context.Context, tenantID string, allowCallback bool) error {
	if ctx == nil || ctx.Err() != nil || tenantID == "" {
		return integrationrepository.ErrConnectionNotFound
	}
	execution, scoped := scope.From(ctx)
	actor, authenticated := session.PrincipalFrom(ctx)
	if authenticated && actor.TenantID != tenantID {
		return integrationrepository.ErrConnectionNotFound
	}
	if !scoped && (!authenticated || actor.ProjectID == "") {
		return nil
	}
	if scoped {
		if scope.ValidateExecution(execution) != nil {
			return integrationrepository.ErrConnectionNotFound
		}
		switch execution.Target.Level {
		case scope.Tenant:
			if execution.Target.TenantID != tenantID {
				return integrationrepository.ErrConnectionNotFound
			}
		case scope.Project:
			if !allowCallback || execution.Capability != "integration.oauth.callback" ||
				execution.PrincipalType != scope.Workload || execution.CallerProjectID != execution.Target.ProjectID {
				return integrationrepository.ErrConnectionNotFound
			}
		default:
			return integrationrepository.ErrConnectionNotFound
		}
	}
	state, err := session.ResolveTenantState(ctx, tenantID)
	if err != nil || !state.Active || (authenticated && actor.ProjectID != "" && actor.ProjectID != state.ProjectID) ||
		(authenticated && actor.SessionGeneration != state.Generation) {
		return integrationrepository.ErrConnectionNotFound
	}
	return nil
}
