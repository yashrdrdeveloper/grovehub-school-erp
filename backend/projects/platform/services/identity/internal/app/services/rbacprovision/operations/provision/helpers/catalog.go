package helpers

import (
	"context"
	"errors"
	"slices"

	coreid "grovehub/libs/core/id"
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	"grovehub/services/identity/internal/app/entity"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	"grovehub/services/identity/internal/app/repository/feature"
	"grovehub/services/identity/internal/app/repository/permission"
	"grovehub/services/identity/internal/app/repository/tenantfeature"
	"grovehub/services/identity/internal/app/services/rbacprovision"
	"grovehub/services/identity/internal/app/services/registry"
)

// RegisterCatalog activates the reviewed platform permissions and entitlements
// using the repositories that own each persisted entity.
func RegisterCatalog(ctx context.Context, manifest rbacprovision.Manifest, features feature.Repository, permissions permission.Repository, entitlements tenantfeature.Repository) error {
	requiredFeatures := make(map[authconstants.FeatureCode]bool)
	for _, definition := range authhelpers.PermissionCatalog() {
		if slices.Contains(manifest.Permissions, definition.Code) && utils.IsNotEmpty(definition.Feature) {
			requiredFeatures[definition.Feature] = true
		}
	}
	for _, definition := range authhelpers.FeatureCatalog() {
		if !requiredFeatures[definition.Code] {
			continue
		}
		id, err := coreid.NewUUIDv7()
		if err != nil {
			return err
		}
		_, err = features.Create(ctx, entity.Feature{FeatureID: id, Code: string(definition.Code), Module: definition.Module, Name: definition.Name})
		if err != nil {
			return err
		}
		stored, err := features.GetByCode(ctx, string(definition.Code))
		if err != nil {
			return err
		}
		if stored.FeatureID == "" || stored.Module != definition.Module {
			return registry.ErrConflict
		}
		if err := features.ActivateByCode(ctx, string(definition.Code)); err != nil {
			return err
		}
		if err := entitlements.Set(ctx, entity.TenantFeature{TenantID: manifest.TenantID, FeatureID: stored.FeatureID, Enabled: true}); err != nil {
			return err
		}
		delete(requiredFeatures, definition.Code)
	}
	if utils.IsNotEmpty(requiredFeatures) {
		return rbacprovision.ErrInvalid
	}
	for _, definition := range authhelpers.PermissionCatalog() {
		if !slices.Contains(manifest.Permissions, definition.Code) {
			continue
		}
		var featureID *string
		if definition.Feature != "" {
			stored, err := features.GetByCode(ctx, string(definition.Feature))
			if errors.Is(err, feature.ErrNotFound) {
				return registry.ErrFeatureMissing
			}
			if err != nil {
				return err
			}
			if stored.Module != definition.Module {
				return registry.ErrConflict
			}
			featureID = &stored.FeatureID
		}
		id, err := coreid.NewUUIDv7()
		if err != nil {
			return err
		}
		_, err = permissions.Create(ctx, entity.Permission{PermissionID: id, Code: string(definition.Code), Module: definition.Module, Name: definition.Name, FeatureID: featureID})
		if err != nil {
			return err
		}
		stored, err := permissions.GetByCode(ctx, string(definition.Code))
		if err != nil {
			return err
		}
		if stored.PermissionID == "" || stored.Module != definition.Module || !sameBinding(stored.FeatureID, featureID) {
			return registry.ErrConflict
		}
		if err := permissions.ActivateByCode(ctx, string(definition.Code)); err != nil {
			return err
		}
	}
	return nil
}

func sameBinding(actual, expected *string) bool {
	if actual == nil || expected == nil {
		return actual == nil && expected == nil
	}
	return *actual == *expected
}
