package impl

import (
	"context"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	eventconstants "grovehub/services/integration/internal/app/constants/authorization"
)

// Mailbox discovery crosses tenant boundaries only for verified provider ingress.
func authorizeMailboxDiscovery(ctx context.Context) error {
	if ctx == nil || ctx.Err() != nil {
		return scope.ErrDenied
	}
	if _, authenticated := session.PrincipalFrom(ctx); authenticated {
		return scope.ErrDenied
	}
	execution, err := scope.Require(ctx, scope.Target{Level: scope.Platform}, eventconstants.GmailPushCapability)
	if err != nil || execution.PrincipalType != scope.System || execution.PrincipalID != eventconstants.GmailPushPrincipal {
		return scope.ErrDenied
	}
	return nil
}

// Renewal enumeration belongs to the local scheduler, never a request scope.
func authorizeRenewal(ctx context.Context) error {
	if ctx == nil || ctx.Err() != nil {
		return scope.ErrDenied
	}
	if _, scoped := scope.From(ctx); scoped {
		return scope.ErrDenied
	}
	if _, authenticated := session.PrincipalFrom(ctx); authenticated {
		return scope.ErrDenied
	}
	return nil
}
