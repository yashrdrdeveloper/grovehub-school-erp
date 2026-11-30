package helpers

import (
	"context"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
)

// CheckProjectAccount denies foreign accounts before password verification,
// authority locks or failed-login auditing. Non-project execution paths retain
// their own authorization contract.
func CheckProjectAccount(ctx context.Context, tenantID *string) error {
	execution, ok := scope.From(ctx)
	if !ok || execution.Target.Level != scope.Project {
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
