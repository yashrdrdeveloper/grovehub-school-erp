package impl

import (
	"context"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	reconciliationauth "grovehub/services/integration/internal/app/constants/authorization"
)

// Reconciliation is a read-only platform diagnostic, including historical
// receipts for inactive tenants. It never inherits a project or user grant.
func authorizeReceiptRead(ctx context.Context, tenantID string) error {
	if ctx == nil || ctx.Err() != nil || tenantID == "" {
		return scope.ErrDenied
	}
	if _, authenticated := session.PrincipalFrom(ctx); authenticated {
		return scope.ErrDenied
	}
	if _, scoped := scope.From(ctx); !scoped {
		return nil
	}
	execution, err := scope.Require(ctx, scope.Target{Level: scope.Platform}, reconciliationauth.ReconciliationScope)
	if err != nil || execution.PrincipalType != scope.Workload || execution.CallerProjectID != "" {
		return scope.ErrDenied
	}
	return nil
}
