package impl

import (
	"context"
	"strings"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/services/identity/internal/app/repository/rbacprovision"
	"grovehub/services/identity/internal/app/repository/rbacprovision/constants"
)

type Readiness struct {
	db *gorm.DB
}

var _ rbacprovision.Readiness = (*Readiness)(nil)

func NewReadiness(db *gorm.DB) rbacprovision.Readiness {
	return &Readiness{db: db}
}

func (reader *Readiness) Require(ctx context.Context, tenantID string) error {
	if reader.db == nil || strings.TrimSpace(tenantID) == "" || strings.TrimSpace(tenantID) != tenantID {
		return rbacprovision.ErrNotReady
	}
	var ready bool
	err := coredatabase.TransactionDB(ctx, reader.db).Raw(
		constants.Provisioned, tenantID,
	).Scan(&ready).Error
	if err != nil {
		return err
	}
	if !ready {
		return rbacprovision.ErrNotReady
	}
	return nil
}
