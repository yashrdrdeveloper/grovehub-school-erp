package impl

import (
	"context"
	"strings"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/identity/internal/app/repository/rbacmigration"
)

type Readiness struct {
	db *gorm.DB
}

var _ rbacmigration.Readiness = (*Readiness)(nil)

func NewReadiness(db *gorm.DB) rbacmigration.Readiness {
	return &Readiness{db: db}
}

func (reader *Readiness) Require(ctx context.Context, tenantID string) error {
	if reader.db == nil || strings.TrimSpace(tenantID) == "" || strings.TrimSpace(tenantID) != tenantID {
		return rbacmigration.ErrNotReady
	}
	var ready bool
	err := coredatabase.TransactionDB(ctx, reader.db).Raw(
		"SELECT EXISTS (SELECT 1 FROM identity.tenant_rbac_provision_receipts WHERE tenant_id = ?)", tenantID,
	).Scan(&ready).Error
	if err != nil {
		return err
	}
	if !ready {
		return rbacmigration.ErrNotReady
	}
	return nil
}
