package helpers

import (
	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/rbacprovision"
	"grovehub/services/identity/internal/app/repository/rbacprovision/constants"
)

// RequireUnprovisioned verifies the tenant and locks the manifest accounts.
// The caller must hold the global and provisioning locks.
func RequireUnprovisioned(db *gorm.DB, m rbacprovision.Manifest) error {
	var existing bool
	if err := db.Raw(constants.Existing, m.TenantID, m.TenantID, m.TenantID).Scan(&existing).Error; err != nil {
		return err
	}
	if existing {
		return rbacprovision.ErrConflict
	}
	for _, a := range m.Administrators {
		var version int64
		row := db.Raw(constants.Account, m.TenantID, a.AccountID).Scan(&version)
		if row.Error != nil {
			return row.Error
		}
		if utils.IsNotEqual(row.RowsAffected, 1) || utils.IsNotEqual(version, a.Version) {
			return rbacprovision.ErrConflict
		}
	}
	return nil
}
