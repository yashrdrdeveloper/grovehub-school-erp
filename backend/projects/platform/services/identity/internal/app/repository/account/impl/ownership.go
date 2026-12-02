package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
)

// checkOwner uses Registry's immutable tenant ownership; global operator calls retain their own boundary.
func checkOwner(ctx context.Context, tenantID *string) error {
	execution, ok := scope.From(ctx)
	if !ok || execution.Target.Level == scope.Platform {
		return nil
	}
	if tenantID == nil || utils.IsEmpty(*tenantID) {
		return accountrepo.ErrNotFound
	}
	if _, err := session.ResolveTenantState(ctx, *tenantID); err != nil {
		return accountrepo.ErrNotFound
	}
	return nil
}
