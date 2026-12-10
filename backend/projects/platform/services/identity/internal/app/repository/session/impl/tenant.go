package impl

import (
	"context"
	"errors"
	errorconstants "grovehub/services/identity/internal/app/constants/error"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	constants "grovehub/services/identity/internal/app/constants/authentication"
	"grovehub/services/identity/internal/app/repository/session"
	queries "grovehub/services/identity/internal/app/repository/session/constants/query"
)

type TenantSessions struct{ db *gorm.DB }

var _ session.ReconciliationStore = (*TenantSessions)(nil)

func NewTenantSessions(db *gorm.DB) session.ReconciliationStore {
	return &TenantSessions{db: db}
}

// ListTenants uses a keyset cursor over tenants with potentially usable
// sessions. The worker wraps at the end so failed tenants are retried.
func (r *TenantSessions) ListTenants(ctx context.Context, after string, limit int) ([]string, error) {
	if utils.IsNull(ctx) || utils.IsNull(r) || utils.IsNull(r.db) {
		return nil, errors.New(errorconstants.TenantReconciliationDatabaseUnavailableMessage)
	}
	if limit < 1 || limit > constants.ReconciliationMaxBatchSize {
		return nil, errors.New(errorconstants.InvalidTenantBatchSizeMessage)
	}
	var tenants []string
	err := r.db.WithContext(ctx).Raw(queries.ListTenants, after, limit).Scan(&tenants).Error
	return tenants, err
}

// RevokeBefore never uses an inequality that could revoke sessions issued
// after a delayed registry response. A repeated call is a no-op.
func (r *TenantSessions) RevokeBefore(ctx context.Context, tenant string, generation int64) (int64, error) {
	if utils.IsNull(ctx) || utils.IsNull(r) || utils.IsNull(r.db) {
		return 0, errors.New(errorconstants.TenantReconciliationDatabaseUnavailableMessage)
	}
	if utils.IsEmpty(tenant) || generation < 1 {
		return 0, errors.New(errorconstants.InvalidTenantRevocationCutoffMessage)
	}
	result := r.db.WithContext(ctx).Exec(queries.RevokeBefore, tenant, generation)
	return result.RowsAffected, result.Error
}
