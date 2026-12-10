package impl

import (
	"context"
	"errors"

	coreannotation "grovehub/libs/core/annotation"
	coredb "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/entity"
	featurerepo "grovehub/services/identity/internal/app/repository/feature"
	"grovehub/services/identity/internal/app/services/projectcatalog/helpers"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
)

// SetEntitlement is a separately authorized project provisioning operation.
// Registry ownership and active generation are resolved independently of input.
func (r *lifecycle) SetEntitlement(ctx context.Context, request projectcatalog.EntitlementRequest) (projectcatalog.EntitlementResult, error) {
	projectID, err := r.validator.OwnerFor(ctx, projectcatalog.EntitlementCapability)
	if err != nil {
		return projectcatalog.EntitlementResult{}, err
	}
	input, err := coreannotation.Process(projectcatalogvalidator.EntitlementInput{ProjectID: projectID, Request: request}, r.validator.EntitlementRules())
	if err != nil {
		return projectcatalog.EntitlementResult{}, err
	}
	request = input.Request
	if utils.IsNull(r) || utils.IsNull(r.db) {
		return projectcatalog.EntitlementResult{}, coredb.ErrMissingDatabase
	}
	if utils.IsNull(r.lookup) || utils.IsNull(r.locker) {
		return projectcatalog.EntitlementResult{}, scope.ErrDenied
	}
	if utils.IsNull(r.features) || utils.IsNull(r.tenantFeatures) {
		return projectcatalog.EntitlementResult{}, coredb.ErrMissingDatabase
	}
	ctx = session.WithTenantStateLookup(ctx, r.lookup)
	state, err := helpers.ResolveActiveTenant(ctx, request.TenantID, projectID)
	if err != nil {
		return projectcatalog.EntitlementResult{}, scope.ErrDenied
	}
	var result projectcatalog.EntitlementResult
	err = r.locker.Run(ctx, request.TenantID, func(tx context.Context) error {
		if _, err := helpers.RequireTenantGeneration(tx, request.TenantID, projectID, state.Generation); err != nil {
			return scope.ErrDenied
		}
		id, err := r.features.ActiveForProject(tx, projectID, request.FeatureCode)
		if err != nil {
			if errors.Is(err, featurerepo.ErrNotFound) {
				return projectcatalog.ErrConflict
			}
			return err
		}
		changed, err := r.tenantFeatures.SetIfChanged(tx, entity.TenantFeature{TenantID: request.TenantID, FeatureID: id, Enabled: *request.Enabled})
		if err != nil {
			return err
		}
		result.Changed = changed
		return nil
	})
	if err != nil {
		return projectcatalog.EntitlementResult{}, err
	}
	return result, nil
}
