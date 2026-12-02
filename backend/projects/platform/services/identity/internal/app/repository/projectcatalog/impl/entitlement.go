package impl

import (
	"context"

	coredb "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/client/projectcatalog"
	authorityimpl "grovehub/services/identity/internal/app/repository/authority/impl"
	"grovehub/services/identity/internal/app/repository/projectcatalog/constants"
	"grovehub/services/identity/internal/app/services/projectcatalog/operations/prepare"
)

// SetEntitlement is a separately authorized project provisioning operation.
// Registry ownership and active generation are resolved independently of input.
func (r *lifecycle) SetEntitlement(ctx context.Context, request projectcatalog.EntitlementRequest) (projectcatalog.EntitlementResult, error) {
	projectID, err := prepare.OwnerFor(ctx, projectcatalog.EntitlementCapability)
	if err != nil {
		return projectcatalog.EntitlementResult{}, err
	}
	request, err = prepare.Entitlement(projectID, request)
	if err != nil {
		return projectcatalog.EntitlementResult{}, err
	}
	if r.db == nil {
		return projectcatalog.EntitlementResult{}, coredb.ErrMissingDatabase
	}
	if r.lookup == nil {
		return projectcatalog.EntitlementResult{}, scope.ErrDenied
	}
	ctx = session.WithTenantStateLookup(ctx, r.lookup)
	state, err := session.ResolveTenantState(ctx, request.TenantID)
	if err != nil || !state.Active || utils.IsNotEqual(state.ProjectID, projectID) {
		return projectcatalog.EntitlementResult{}, scope.ErrDenied
	}
	var result projectcatalog.EntitlementResult
	err = authorityimpl.New(r.db).Run(ctx, request.TenantID, func(tx context.Context) error {
		current, err := session.ResolveTenantState(tx, request.TenantID)
		if err != nil || !current.Active || utils.IsNotEqual(current.ProjectID, projectID) || current.Generation != state.Generation {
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
		result.Changed = write.RowsAffected == 1
		return nil
	})
	if err != nil {
		return projectcatalog.EntitlementResult{}, err
	}
	return result, nil
}
