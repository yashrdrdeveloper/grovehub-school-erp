package impl

import (
	"context"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/role"
)

type DraftInspector struct {
	db *gorm.DB
}

var _ role.DraftInspector = (*DraftInspector)(nil)

func NewDraftInspector(db *gorm.DB) role.DraftInspector {
	return &DraftInspector{db: db}
}

func (reader *DraftInspector) Require(ctx context.Context, tenantID string, roleID string, version int64) error {
	if utils.IsNull(ctx) || utils.IsNull(reader) || utils.IsNull(reader.db) || !coredatabase.TransactionActive(ctx) {
		return coredatabase.ErrMissingDatabase
	}
	return checkDraft(coredatabase.TransactionDB(ctx, reader.db), role.DraftPermissionUpdate{TenantID: tenantID, RoleID: roleID, Version: version})
}
