package cutover

import (
	"context"
	"time"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

const RecentAuthenticationWindow = 5 * time.Minute

type Gate struct {
	lookup session.TenantStateLookup
}

func New(lookup session.TenantStateLookup) *Gate {
	return &Gate{lookup: lookup}
}

// Configured verifies that execution belongs to the authenticated actor and
// the live Registry tenant. Unscoped execution always fails closed.
func (gate *Gate) Configured(ctx context.Context) bool {
	actor, err := principal.RequireTenant(ctx)
	if err != nil || gate == nil || gate.lookup == nil {
		return false
	}
	execution, scoped := scope.From(ctx)
	if !scoped {
		return false
	}

	if scope.ValidateExecution(execution) != nil || execution.PrincipalType != scope.User ||
		execution.Target.Level != scope.Tenant ||
		utils.IsNotEqual(execution.Target.ProjectID, actor.ProjectID) || utils.IsNotEqual(execution.Target.TenantID, actor.TenantID) ||
		utils.IsNotEqual(execution.CallerProjectID, actor.ProjectID) || utils.IsNotEqual(execution.PrincipalID, actor.AccountID) ||
		utils.IsNotEqual(execution.SessionID, actor.SessionID) || actor.SessionGeneration < 1 {
		return false
	}
	state, err := gate.lookup(ctx, actor.TenantID)
	return err == nil && ctx.Err() == nil && state.Active && utils.IsEqual(state.ProjectID, actor.ProjectID) &&
		state.Generation == actor.SessionGeneration
}

func (gate *Gate) Require(ctx context.Context) error {
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	if !gate.Configured(ctx) {
		return authorization.ErrForbidden
	}
	if actor.AuthenticatedAt.IsZero() || actor.AuthenticatedAt.After(time.Now().UTC()) {
		return principal.ErrRecentAuthenticationRequired
	}
	return principal.Recent(ctx, RecentAuthenticationWindow)
}
