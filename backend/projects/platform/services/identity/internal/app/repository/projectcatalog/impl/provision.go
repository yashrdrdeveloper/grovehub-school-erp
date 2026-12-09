package impl

import (
	"context"

	"gorm.io/gorm"

	coreannotation "grovehub/libs/core/annotation"
	coredb "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/repository/authority"
	"grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/repository/projectcatalog/helpers"
	rolehelpers "grovehub/services/identity/internal/app/repository/role/helpers"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
	validation "grovehub/services/identity/internal/app/validators/projectcatalog/impl"
)

type provisioner struct {
	db            *gorm.DB
	lookup        session.TenantStateLookup
	locker        authority.Locker
	authorization authorization.Repository
}

var _ projectcatalog.Provisioner = (*provisioner)(nil)

func NewProvisioner(db *gorm.DB, lookup session.TenantStateLookup, locker authority.Locker, snapshots authorization.Repository) projectcatalog.Provisioner {
	return &provisioner{db: db, lookup: lookup, locker: locker, authorization: snapshots}
}

// Provision is the narrow first-grant exception to ordinary actor delegation.
// It cannot grant platform permissions or modify any existing role.
func (r *provisioner) Provision(ctx context.Context, request projectcatalog.ProvisionRequest) (projectcatalog.ProvisionResult, error) {
	projectID, err := validation.NewProjectCatalogValidator().OwnerFor(ctx, projectcatalog.ProvisionCapability)
	if err != nil {
		return projectcatalog.ProvisionResult{}, err
	}
	input, err := coreannotation.Process(projectcatalogvalidator.ProvisionInput{ProjectID: projectID, Request: request}, validation.NewProjectCatalogValidator().ProvisionRules())
	if err != nil {
		return projectcatalog.ProvisionResult{}, err
	}
	request = input.Request
	if utils.IsNull(r) || utils.IsNull(r.db) {
		return projectcatalog.ProvisionResult{}, coredb.ErrMissingDatabase
	}
	if utils.IsNull(r.lookup) || utils.IsNull(r.locker) || utils.IsNull(r.authorization) || coredb.TransactionActive(ctx) {
		return projectcatalog.ProvisionResult{}, scope.ErrDenied
	}
	execution, _ := scope.From(ctx)
	ctx = session.WithTenantStateLookup(ctx, r.lookup)
	state, err := helpers.ResolveActiveTenant(ctx, request.TenantID, projectID)
	if err != nil {
		return projectcatalog.ProvisionResult{}, scope.ErrDenied
	}
	var result projectcatalog.ProvisionResult
	err = r.locker.Run(ctx, request.TenantID, func(tx context.Context) error {
		current, err := helpers.RequireTenantGeneration(tx, request.TenantID, projectID, state.Generation)
		if err != nil {
			return scope.ErrDenied
		}
		db := coredb.TransactionDB(tx, r.db)
		if err := r.checkAdministrator(tx, db, request); err != nil {
			return err
		}
		codes, err := helpers.ProjectPermissionCodes(projectID, request)
		if err != nil {
			return err
		}
		ids, err := rolehelpers.ResolveTenantPermissionIDs(tx, db, request.TenantID, codes)
		if err != nil {
			return err
		}
		if err := helpers.RequireFirstGrant(db, request.TenantID, ids); err != nil {
			return err
		}
		roleID, err := helpers.CreateDelegationRole(db, request.TenantID)
		if err != nil {
			return err
		}
		if err := helpers.RecordFirstGrants(db, request, projectID, roleID, execution, current.Generation, ids); err != nil {
			return err
		}
		if err := helpers.AssignDelegationRole(db, request, roleID); err != nil {
			return err
		}
		if err := r.verifyDelegation(tx, request, codes); err != nil {
			return err
		}
		result = projectcatalog.ProvisionResult{RoleID: roleID, AccountVersion: request.AccountVersion + 1, PermissionsGranted: len(ids)}
		return nil
	})
	if err != nil {
		return projectcatalog.ProvisionResult{}, err
	}
	return result, nil
}
