package impl

import (
	"context"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
)

// NewTenantStateLookup exposes the service-owned Registry projection through
// the local Platform session dependency.
func NewTenantStateLookup(db *gorm.DB) session.TenantStateLookup {
	model := New(db)
	return func(ctx context.Context, tenantID string) (session.TenantState, error) {
		if db == nil || ctx == nil || ctx.Err() != nil || utils.ValidateUUID(tenantID) != nil {
			return session.TenantState{}, session.ErrTenantDenied
		}
		state, err := model.TenantStateByTenant(ctx, tenantID)
		if err != nil || state.Generation < 1 || utils.ValidateUUID(state.ProjectID) != nil {
			return session.TenantState{}, session.ErrTenantDenied
		}
		return state, nil
	}
}
