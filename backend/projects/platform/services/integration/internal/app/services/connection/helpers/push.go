package helpers

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	schoolgateway "grovehub/libs/platform/session"
	eventconstants "grovehub/services/integration/internal/app/constants/events"
)

// RequireVerifiedPush is the provider ingress authorization boundary.
func RequireVerifiedPush(ctx context.Context) error {
	if ctx == nil || ctx.Err() != nil {
		return scope.ErrDenied
	}
	execution, err := scope.Require(ctx, scope.Target{Level: scope.Platform}, eventconstants.GmailPushCapability)
	if err != nil || execution.PrincipalType != scope.System || execution.PrincipalID != eventconstants.GmailPushPrincipal {
		return scope.ErrDenied
	}
	return nil
}

// MailboxExecution derives a narrowly scoped internal execution only after
// authenticated provider ingress and a live, authoritative tenant lookup.
// The tenant ID must come from a stored matching connection.
func MailboxExecution(ctx context.Context, tenantID string) (context.Context, bool, error) {
	if err := RequireVerifiedPush(ctx); err != nil {
		return nil, false, err
	}
	lookup, ok := ctx.Value(tenantStateKey{}).(schoolgateway.TenantStateLookup)
	if !ok || lookup == nil || tenantID == "" {
		return nil, false, scope.ErrDenied
	}
	state, err := lookup(ctx, tenantID)
	if err != nil {
		return nil, false, err
	}
	if state.Generation < 1 || utils.ValidateUUID(state.ProjectID) != nil {
		return nil, false, scope.ErrDenied
	}
	if !state.Active {
		return nil, false, nil
	}
	execution, _ := scope.From(ctx)
	execution.Target = scope.Target{Level: scope.Tenant, ProjectID: state.ProjectID, TenantID: tenantID}
	execution.Capability = eventconstants.MailboxPublishCapability
	verified, err := scope.WithVerifiedExecution(ctx, execution)
	return verified, err == nil, err
}
