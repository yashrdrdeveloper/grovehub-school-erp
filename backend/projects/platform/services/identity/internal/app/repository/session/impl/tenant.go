package impl

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	queries "grovehub/services/identity/internal/app/repository/session/constants"
)

type TenantSessions struct{ db *gorm.DB }

func NewTenantSessions(db *gorm.DB) *TenantSessions { return &TenantSessions{db: db} }

// ListTenants uses a keyset cursor over tenants with potentially usable
// sessions. The worker wraps at the end so failed tenants are retried.
func (r *TenantSessions) ListTenants(ctx context.Context, after string, limit int) ([]string, error) {
	if limit < 1 || limit > 100 {
		return nil, errors.New("invalid tenant batch size")
	}
	var tenants []string
	err := r.db.WithContext(ctx).Raw(queries.ListTenants, after, limit).Scan(&tenants).Error
	return tenants, err
}

// RevokeBefore never uses an inequality that could revoke sessions issued
// after a delayed registry response. A repeated call is a no-op.
func (r *TenantSessions) RevokeBefore(ctx context.Context, tenant string, generation int64) (int64, error) {
	if utils.IsEmpty(tenant) || generation < 1 {
		return 0, errors.New("invalid tenant revocation cutoff")
	}
	result := r.db.WithContext(ctx).Exec(queries.RevokeBefore, tenant, generation)
	return result.RowsAffected, result.Error
}
