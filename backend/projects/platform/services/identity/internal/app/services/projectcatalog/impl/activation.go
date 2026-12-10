package impl

import (
	"context"
	"errors"

	coreannotation "grovehub/libs/core/annotation"
	coredb "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/client/projectcatalog"
	featurerepo "grovehub/services/identity/internal/app/repository/feature"
	permissionrepo "grovehub/services/identity/internal/app/repository/permission"
	queries "grovehub/services/identity/internal/app/services/authorization/authority/constants/query"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
)

// Activate never assigns a role or enables a tenant entitlement.
func (r *lifecycle) Activate(ctx context.Context, request projectcatalog.ActivationRequest) (projectcatalog.ActivationResult, error) {
	projectID, err := r.validator.OwnerFor(ctx, projectcatalog.ActivationCapability)
	if err != nil {
		return projectcatalog.ActivationResult{}, err
	}
	input, err := coreannotation.Process(projectcatalogvalidator.ActivationInput{ProjectID: projectID, Request: request}, r.validator.ActivationRules())
	if err != nil {
		return projectcatalog.ActivationResult{}, err
	}
	batch := input.Request
	if utils.IsNull(r) || utils.IsNull(r.db) {
		return projectcatalog.ActivationResult{}, coredb.ErrMissingDatabase
	}
	if utils.IsNull(r.features) || utils.IsNull(r.permissions) {
		return projectcatalog.ActivationResult{}, coredb.ErrMissingDatabase
	}
	if coredb.TransactionActive(ctx) {
		return projectcatalog.ActivationResult{}, scope.ErrDenied
	}
	var result projectcatalog.ActivationResult
	err = coredb.RunTransaction(ctx, r.db, func(tx context.Context) error {
		db := coredb.TransactionDB(tx, r.db)
		if err := db.Exec(queries.LockGlobalExclusive).Error; err != nil {
			return err
		}
		for _, code := range batch.Features {
			changed, err := r.features.ActivateForProject(tx, projectID, code)
			if errors.Is(err, featurerepo.ErrNotFound) {
				err = projectcatalog.ErrConflict
			}
			if err != nil {
				return err
			}
			result.FeaturesActivated += changed
		}
		for _, code := range batch.Permissions {
			changed, err := r.permissions.ActivateForProject(tx, projectID, code)
			if errors.Is(err, permissionrepo.ErrNotFound) {
				err = projectcatalog.ErrConflict
			}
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
