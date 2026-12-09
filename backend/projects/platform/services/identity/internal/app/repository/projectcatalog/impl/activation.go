package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	coredb "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/client/projectcatalog"
	authority "grovehub/services/identity/internal/app/repository/authority/constants"
	"grovehub/services/identity/internal/app/repository/projectcatalog/constants"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
	validation "grovehub/services/identity/internal/app/validators/projectcatalog/impl"
)

// Activate never assigns a role or enables a tenant entitlement.
func (r *lifecycle) Activate(ctx context.Context, request projectcatalog.ActivationRequest) (projectcatalog.ActivationResult, error) {
	projectID, err := validation.NewProjectCatalogValidator().OwnerFor(ctx, projectcatalog.ActivationCapability)
	if err != nil {
		return projectcatalog.ActivationResult{}, err
	}
	input, err := coreannotation.Process(projectcatalogvalidator.ActivationInput{ProjectID: projectID, Request: request}, validation.NewProjectCatalogValidator().ActivationRules())
	if err != nil {
		return projectcatalog.ActivationResult{}, err
	}
	batch := input.Request
	if utils.IsNull(r) || utils.IsNull(r.db) {
		return projectcatalog.ActivationResult{}, coredb.ErrMissingDatabase
	}
	if coredb.TransactionActive(ctx) {
		return projectcatalog.ActivationResult{}, scope.ErrDenied
	}
	var result projectcatalog.ActivationResult
	err = coredb.RunTransaction(ctx, r.db, func(tx context.Context) error {
		db := coredb.TransactionDB(tx, r.db)
		if err := db.Exec(authority.LockGlobalExclusive).Error; err != nil {
			return err
		}
		for _, code := range batch.Features {
			changed, err := activate(db, constants.ActivateFeature, constants.ActiveFeature, projectID, code)
			if err != nil {
				return err
			}
			result.FeaturesActivated += changed
		}
		for _, code := range batch.Permissions {
			changed, err := activate(db, constants.ActivatePermission, constants.ActivePermission, projectID, code)
			if err != nil {
				return err
			}
			result.PermissionsActivated += changed
		}
		return nil
	})
	if err != nil {
		return projectcatalog.ActivationResult{}, err
	}
	return result, nil
}
