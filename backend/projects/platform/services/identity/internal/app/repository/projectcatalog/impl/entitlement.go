package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	coredb "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/repository/projectcatalog/constants"
	"grovehub/services/identity/internal/app/repository/projectcatalog/helpers"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
	validation "grovehub/services/identity/internal/app/validators/projectcatalog/impl"
)

// SetEntitlement is a separately authorized project provisioning operation.
// Registry ownership and active generation are resolved independently of input.
func (r *lifecycle) SetEntitlement(ctx context.Context, request projectcatalog.EntitlementRequest) (projectcatalog.EntitlementResult, error) {
	projectID, err := validation.NewProjectCatalogValidator().OwnerFor(ctx, projectcatalog.EntitlementCapability)
	if err != nil {
		return projectcatalog.EntitlementResult{}, err
	}
	input, err := coreannotation.Process(projectcatalogvalidator.EntitlementInput{ProjectID: projectID, Request: request}, validation.NewProjectCatalogValidator().EntitlementRules())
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
		db := coredb.TransactionDB(tx, r.db)
		id, err := activeID(db, constants.ActiveFeature, projectID, request.FeatureCode)
		if err != nil {
			return err
		}
		write := db.Exec(constants.SetEntitlement, request.TenantID, id, *request.Enabled)
		if write.Error != nil {
			return write.Error
		}
		result.Changed = utils.IsEqual(write.RowsAffected, 1)
		return nil
	})
	if err != nil {
		return projectcatalog.EntitlementResult{}, err
	}
	return result, nil
}
