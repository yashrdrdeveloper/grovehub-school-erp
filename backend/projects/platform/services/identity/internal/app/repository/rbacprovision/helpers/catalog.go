package helpers

import (
	"slices"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"

	"grovehub/services/identity/internal/app/repository/rbacprovision"
	"grovehub/services/identity/internal/app/repository/rbacprovision/constants"
	registryhelpers "grovehub/services/identity/internal/app/repository/registry/helpers"
)

// RegisterCatalog activates only the platform permissions and features in the reviewed manifest.
func RegisterCatalog(db *gorm.DB, m rbacprovision.Manifest) error {
	// Derive initial entitlements from the reviewed platform permission manifest.
	// Project permissions require their separate Registry-backed lifecycle.
	requiredFeatures := make(map[authconstants.FeatureCode]bool)
	for _, definition := range authhelpers.PermissionCatalog() {
		if slices.Contains(m.Permissions, definition.Code) && utils.IsNotEmpty(definition.Feature) {
			requiredFeatures[definition.Feature] = true
		}
	}
	for _, definition := range authhelpers.FeatureCatalog() {
		if !requiredFeatures[definition.Code] {
			continue
		}
		if _, err := registryhelpers.RegisterFeature(db, definition); err != nil {
			return err
		}
		if err := db.Exec(constants.ActivateFeature, definition.Code).Error; err != nil {
			return err
		}
		if err := db.Exec(constants.Entitlement, m.TenantID, definition.Code).Error; err != nil {
			return err
		}
		delete(requiredFeatures, definition.Code)
	}
	if utils.IsNotEmpty(requiredFeatures) {
		return rbacprovision.ErrInvalid
	}
	for _, definition := range authhelpers.PermissionCatalog() {
		if !slices.Contains(m.Permissions, definition.Code) {
			continue
		}
		if _, err := registryhelpers.RegisterPermission(db, definition); err != nil {
			return err
		}
		if err := db.Exec(constants.ActivatePermission, definition.Code).Error; err != nil {
			return err
		}
	}
	return nil
}
