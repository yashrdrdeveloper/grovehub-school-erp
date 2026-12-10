package impl

import (
	"context"
	"errors"

	coreid "grovehub/libs/core/id"
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/feature"
	"grovehub/services/identity/internal/app/repository/permission"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/registry"
	"grovehub/services/identity/internal/app/services/registry/helpers"
	"grovehub/services/identity/internal/app/services/registry/operations/register"
)

type Operation struct {
	features    feature.Repository
	permissions permission.Repository
	guard       authority.GlobalGuard
}

var _ register.Operation = (*Operation)(nil)

func New(features feature.Repository, permissions permission.Repository, guard authority.GlobalGuard) register.Operation {
	return &Operation{features: features, permissions: permissions, guard: guard}
}

func (operation *Operation) Execute(ctx context.Context, request registry.Request) (registry.Result, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.features) || utils.IsNull(operation.permissions) || utils.IsNull(operation.guard) {
		return registry.Result{}, authorization.ErrUnavailable
	}
	batch, err := helpers.PrepareBatch(request)
	if err != nil {
		return registry.Result{}, err
	}
	var result registry.Result
	err = operation.guard.Run(ctx, func(tx context.Context) error {
		for _, definition := range batch.Features {
			created, err := operation.registerFeature(tx, definition)
			if err != nil {
				return err
			}
			if created {
				result.FeaturesCreated++
			}
		}
		for _, definition := range batch.Permissions {
			created, err := operation.registerPermission(tx, definition)
			if err != nil {
				return err
			}
			if created {
				result.PermissionsCreated++
			}
		}
		return nil
	})
	if err != nil {
		return registry.Result{}, err
	}
	return result, nil
}

func (operation *Operation) registerFeature(ctx context.Context, definition authconstants.FeatureDefinition) (bool, error) {
	featureID, err := coreid.NewUUIDv7()
	if err != nil {
		return false, err
	}
	created, err := operation.features.Create(ctx, entity.Feature{
		FeatureID: featureID,
		Code:      string(definition.Code),
		Module:    definition.Module,
		Name:      definition.Name,
	})
	if err != nil {
		return false, err
	}
	stored, err := operation.features.GetByCode(ctx, string(definition.Code))
	if errors.Is(err, feature.ErrNotFound) {
		return false, registry.ErrFeatureMissing
	}
	if err != nil {
		return false, err
	}
	if stored.FeatureID == "" || stored.Module != definition.Module {
		return false, registry.ErrConflict
	}
	return created, nil
}

func (operation *Operation) registerPermission(ctx context.Context, definition authconstants.PermissionDefinition) (bool, error) {
	var featureID *string
	if definition.Feature != "" {
		stored, err := operation.features.GetByCode(ctx, string(definition.Feature))
		if errors.Is(err, feature.ErrNotFound) {
			return false, registry.ErrFeatureMissing
		}
		if err != nil {
			return false, err
		}
		if stored.Module != definition.Module {
			return false, registry.ErrConflict
		}
		featureID = &stored.FeatureID
	}
	permissionID, err := coreid.NewUUIDv7()
	if err != nil {
		return false, err
	}
	created, err := operation.permissions.Create(ctx, entity.Permission{
		PermissionID: permissionID,
		Code:         string(definition.Code),
		Module:       definition.Module,
		Name:         definition.Name,
		FeatureID:    featureID,
	})
	if err != nil {
		return false, err
	}
	stored, err := operation.permissions.GetByCode(ctx, string(definition.Code))
	if err != nil {
		return false, err
	}
	if stored.PermissionID == "" || stored.Module != definition.Module || !sameFeatureBinding(stored.FeatureID, featureID) {
		return false, registry.ErrConflict
	}
	return created, nil
}

func sameFeatureBinding(actual *string, expected *string) bool {
	if actual == nil || expected == nil {
		return actual == nil && expected == nil
	}
	return *actual == *expected
}
