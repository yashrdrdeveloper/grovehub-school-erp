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
	tenantfeaturerepo "grovehub/services/identity/internal/app/repository/tenantfeature"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/projectcatalog/helpers"
	entitlementoperation "grovehub/services/identity/internal/app/services/projectcatalog/operations/entitlement"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
)

type EntitlementSetter struct {
	lookup         session.TenantStateLookup
	locker         authority.Locker
	validator      projectcatalogvalidator.Validator
	features       featurerepo.ProjectLifecycleRepository
	tenantFeatures tenantfeaturerepo.ChangeRepository
}

var _ entitlementoperation.EntitlementSetter = (*EntitlementSetter)(nil)

func New(lookup session.TenantStateLookup, locker authority.Locker, validator projectcatalogvalidator.Validator, features featurerepo.ProjectLifecycleRepository, tenantFeatures tenantfeaturerepo.ChangeRepository) entitlementoperation.EntitlementSetter {
	return &EntitlementSetter{lookup: lookup, locker: locker, validator: validator, features: features, tenantFeatures: tenantFeatures}
}

// SetEntitlement is a separately authorized project provisioning operation.
// Registry ownership and active generation are resolved independently of input.
func (r *EntitlementSetter) SetEntitlement(ctx context.Context, request projectcatalog.EntitlementRequest) (projectcatalog.EntitlementResult, error) {
	if utils.IsNull(r) || utils.IsNull(r.validator) {
		return projectcatalog.EntitlementResult{}, coredb.ErrMissingDatabase
	}
	projectID, err := r.validator.OwnerFor(ctx, projectcatalog.EntitlementCapability)
	if err != nil {
		return projectcatalog.EntitlementResult{}, err
	}
	input, err := coreannotation.Process(projectcatalogvalidator.EntitlementInput{ProjectID: projectID, Request: request}, r.validator.EntitlementRules())
	if err != nil {
		return projectcatalog.EntitlementResult{}, err
	}
	request = input.Request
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
