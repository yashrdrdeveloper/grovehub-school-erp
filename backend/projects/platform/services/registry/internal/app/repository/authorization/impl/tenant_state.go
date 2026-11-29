package impl

import (
	"context"

	"gorm.io/gorm"
	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
)

// NewTenantStateLookup is a local service dependency, not a remote endpoint.
// Registry tenant IDs are globally unique, so the stored owner is authoritative.
func NewTenantStateLookup(db *gorm.DB) session.TenantStateLookup {
	return func(ctx context.Context, tenantID string) (session.TenantState, error) {
		if db == nil || ctx == nil || ctx.Err() != nil || utils.ValidateUUID(tenantID) != nil {
			return session.TenantState{}, session.ErrTenantDenied
		}
		var state session.TenantState
		result := coredatabase.TransactionDB(ctx, db).Raw(
			"SELECT t.project_id::text AS project_id, t.session_generation AS generation, (p.status = 'ACTIVE' AND t.status = 'ACTIVE') AS active FROM registry.tenants t JOIN registry.projects p ON p.project_id = t.project_id WHERE t.tenant_id = ?",
			tenantID).Scan(&state)
		if result.Error != nil || result.RowsAffected != 1 || state.Generation < 1 || utils.ValidateUUID(state.ProjectID) != nil {
			return session.TenantState{}, session.ErrTenantDenied
		}
		return state, nil
	}
}
