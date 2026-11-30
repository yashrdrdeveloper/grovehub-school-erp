package helpers

import (
	"context"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
)

// CheckProjectAccount denies foreign accounts before password verification,
// authority locks or failed-login auditing. Tenant-scoped execution also
// cannot access an account owned by a different tenant.
func CheckProjectAccount(ctx context.Context, tenantID *string) error {
	execution, ok := scope.From(ctx)
	if !ok || execution.Target.Level == scope.Platform {
		return nil
	}
	if tenantID == nil || *tenantID == "" {
		return scope.ErrDenied
	}
	_, err := session.ResolveTenantState(ctx, *tenantID)
	if err != nil {
		return scope.ErrDenied
	}
	return nil
}
