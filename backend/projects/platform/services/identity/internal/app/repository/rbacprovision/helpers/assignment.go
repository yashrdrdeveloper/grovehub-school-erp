package helpers

import (
	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/rbacprovision"
	"grovehub/services/identity/internal/app/repository/rbacprovision/constants"
)

// AssignAdministrators assigns the initial role and advances each locked account version.
func AssignAdministrators(db *gorm.DB, m rbacprovision.Manifest, operator string, roleID string) error {
	for _, a := range m.Administrators {
		if err := db.Exec(constants.Assignment, m.TenantID, a.AccountID, roleID, operator).Error; err != nil {
			return err
		}
		update := db.Exec(constants.Advance, m.TenantID, a.AccountID, a.Version)
		if update.Error != nil {
			return update.Error
		}
		if utils.IsNotEqual(update.RowsAffected, 1) {
			return rbacprovision.ErrConflict
		}
	}
	return nil
}
