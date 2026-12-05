package helpers

import (
	"gorm.io/gorm"

	coreid "grovehub/libs/core/id"
	"grovehub/services/identity/internal/app/repository/rbacprovision"
	"grovehub/services/identity/internal/app/repository/rbacprovision/constants"
)

// CreateRole persists the initial administrator role and its reviewed permission grants.
func CreateRole(db *gorm.DB, m rbacprovision.Manifest, operator string, ids []string) (string, error) {
	roleID, err := coreid.NewUUIDv7()
	if err != nil {
		return "", err
	}
	if err := db.Exec(constants.Role, roleID, m.TenantID, operator, operator).Error; err != nil {
		return "", err
	}
	if err := db.Exec(constants.Persona, m.TenantID, roleID).Error; err != nil {
		return "", err
	}
	for _, id := range ids {
		if err := db.Exec(constants.Grant, m.TenantID, roleID, id, operator).Error; err != nil {
			return "", err
		}
	}
	return roleID, nil
}
