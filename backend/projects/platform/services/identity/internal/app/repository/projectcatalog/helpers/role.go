package helpers

import (
	"strings"

	"gorm.io/gorm"

	coreid "grovehub/libs/core/id"
	"grovehub/services/identity/internal/app/repository/projectcatalog/constants"
)

// CreateDelegationRole persists a new project delegation role and its persona.
func CreateDelegationRole(db *gorm.DB, tenantID string) (string, error) {
	roleID, err := coreid.NewUUIDv7()
	if err != nil {
		return "", err
	}
	name := constants.DelegationRoleNamePrefix + roleID
	normalizedName := strings.ToLower(name)
	if err := db.Exec(constants.InsertProvisionRole, roleID, tenantID, name, normalizedName, normalizedName).Error; err != nil {
		return "", err
	}
	if err := db.Exec(constants.InsertProvisionPersona, tenantID, roleID).Error; err != nil {
		return "", err
	}
	return roleID, nil
}
