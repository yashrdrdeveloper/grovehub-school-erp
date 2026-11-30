package cutover

import (
	"context"
	"time"

	core "grovehub/libs/core/gateway"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"

	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

const RecentAuthenticationWindow = 5 * time.Minute

type Gate struct {
	tenantID string
	lookup   session.TenantStateLookup
}

func New(tenantID string, lookups ...session.TenantStateLookup) *Gate {
	gate := &Gate{tenantID: tenantID}
	if len(lookups) == 1 {
		gate.lookup = lookups[0]
	}
	return gate
}

// Configured verifies that execution belongs to the authenticated actor and
// the live Registry tenant. Legacy credentials cannot widen their static grant.
func (gate *Gate) Configured(ctx context.Context) bool {
	actor, err := principal.RequireTenant(ctx)
	if err != nil || gate == nil {
		return false
	}
	execution, scoped := scope.From(ctx)
	_, legacy := core.WorkloadFrom(ctx)
	if gate.lookup != nil && scoped && !legacy {
		if scope.ValidateExecution(execution) != nil || execution.PrincipalType != scope.User ||
			execution.Target.Level != scope.Tenant ||
			execution.Target.ProjectID != actor.ProjectID || execution.Target.TenantID != actor.TenantID ||
			execution.CallerProjectID != actor.ProjectID || execution.PrincipalID != actor.AccountID ||
			execution.SessionID != actor.SessionID || actor.SessionGeneration < 1 {
			return false
		}
		state, err := gate.lookup(ctx, actor.TenantID)
		return err == nil && ctx.Err() == nil && state.Active && state.ProjectID == actor.ProjectID &&
			state.Generation == actor.SessionGeneration
	}
	return gate.tenantID != "" && gate.tenantID == actor.TenantID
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

type Executor struct {
	gate *Gate
	effect approval.Executor
}

var _ approval.Executor = (*Executor)(nil)

func Wrap(gate *Gate, effect approval.Executor) approval.Executor {
	return &Executor{gate: gate, effect: effect}
}

func (executor *Executor) Execute(ctx context.Context, requestID string, version int64) (entity.ApprovalRequest, error) {
	if err := executor.gate.Require(ctx); err != nil {
		return entity.ApprovalRequest{}, err
	}
	if executor.effect == nil {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	return executor.effect.Execute(ctx, requestID, version)
}
