package ownership

import (
	"context"

	"github.com/google/uuid"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
)

// Project resolves Registry ownership. Unscoped offline callers without a
// resolver may use only the static platform catalog, never project permissions.
func Project(ctx context.Context, tenantID string) (string, error) {
	if ctx == nil || ctx.Err() != nil || tenantID == "" {
		return "", scope.ErrDenied
	}
	execution, scoped := scope.From(ctx)
	actor, authenticated := session.PrincipalFrom(ctx)
	if authenticated && actor.TenantID != tenantID {
		return "", scope.ErrDenied
	}
	state, err := session.ResolveTenantState(ctx, tenantID)
	if err != nil {
		if scoped || (authenticated && actor.ProjectID != "") {
			return "", scope.ErrDenied
		}
		return "", nil
	}
	id, err := uuid.Parse(state.ProjectID)
	if err != nil || id == uuid.Nil || id.String() != state.ProjectID || !state.Active ||
		(authenticated && actor.ProjectID != "" && actor.ProjectID != state.ProjectID) ||
		(scoped && execution.Target.Level == scope.Platform) {
		return "", scope.ErrDenied
	}
	return state.ProjectID, nil
}
