package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	coredb "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/client/projectcatalog"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	accountrolerepo "grovehub/services/identity/internal/app/repository/accountrole"
	permissionrepo "grovehub/services/identity/internal/app/repository/permission"
	projectreceipt "grovehub/services/identity/internal/app/repository/projectpermissionprovisionreceipt"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	rolepermissionrepo "grovehub/services/identity/internal/app/repository/rolepermission"
	rolepersonarepo "grovehub/services/identity/internal/app/repository/rolepersona"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/authorization/readmodel"
	"grovehub/services/identity/internal/app/services/projectcatalog/helpers"
	provisionoperation "grovehub/services/identity/internal/app/services/projectcatalog/operations/provision"
	rolehelpers "grovehub/services/identity/internal/app/services/role/helpers"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
)

type provisioner struct {
	lookup           session.TenantStateLookup
	locker           authority.Locker
	authorization    authorization.Repository
	validator        projectcatalogvalidator.Validator
	roles            rolerepo.ProvisioningRepository
	personas         rolepersonarepo.Repository
	grants           rolepermissionrepo.ProvisioningRepository
	assignments      accountrolerepo.ProvisioningRepository
	accounts         accountrepo.VersionWriter
	accountLocks     accountrepo.ProvisioningLocker
	assignmentReader accountrolerepo.AssignmentReader
	permissionReader permissionrepo.TenantCatalogReader
	receipts         projectreceipt.Repository
}

var _ projectcatalog.Provisioner = (*provisioner)(nil)
var _ provisionoperation.BootstrapProvisioner = (*provisioner)(nil)

func NewProvisioner(lookup session.TenantStateLookup, locker authority.Locker, snapshots authorization.Repository, validator projectcatalogvalidator.Validator, roles rolerepo.ProvisioningRepository, personas rolepersonarepo.Repository, grants rolepermissionrepo.ProvisioningRepository, assignments accountrolerepo.ProvisioningRepository, accounts accountrepo.VersionWriter, receipts projectreceipt.Repository, accountLocks accountrepo.ProvisioningLocker, assignmentReader accountrolerepo.AssignmentReader, permissionReader permissionrepo.TenantCatalogReader) projectcatalog.Provisioner {
	return &provisioner{lookup: lookup, locker: locker, authorization: snapshots, validator: validator, roles: roles, personas: personas, grants: grants, assignments: assignments, accounts: accounts, receipts: receipts, accountLocks: accountLocks, assignmentReader: assignmentReader, permissionReader: permissionReader}
}

// Provision is the narrow first-grant exception to ordinary actor delegation.
// It cannot grant platform permissions or modify any existing role.
func (r *provisioner) Provision(ctx context.Context, request projectcatalog.ProvisionRequest) (projectcatalog.ProvisionResult, error) {
	if utils.IsNull(r) || utils.IsNull(r.validator) {
		return projectcatalog.ProvisionResult{}, coredb.ErrMissingDatabase
	}
	projectID, err := r.validator.OwnerFor(ctx, projectcatalog.ProvisionCapability)
	if err != nil {
		return projectcatalog.ProvisionResult{}, err
	}
	input, err := coreannotation.Process(projectcatalogvalidator.ProvisionInput{ProjectID: projectID, Request: request}, r.validator.ProvisionRules())
	if err != nil {
		return projectcatalog.ProvisionResult{}, err
	}
	request = input.Request
	if utils.IsNull(r.lookup) || utils.IsNull(r.locker) || utils.IsNull(r.authorization) || coredb.TransactionActive(ctx) {
		return projectcatalog.ProvisionResult{}, scope.ErrDenied
	}
	if utils.IsNull(r.roles) || utils.IsNull(r.personas) || utils.IsNull(r.grants) || utils.IsNull(r.assignments) ||
		utils.IsNull(r.accounts) || utils.IsNull(r.accountLocks) || utils.IsNull(r.assignmentReader) ||
		utils.IsNull(r.permissionReader) || utils.IsNull(r.receipts) {
		return projectcatalog.ProvisionResult{}, coredb.ErrMissingDatabase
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
		if err := r.checkAdministrator(tx, request); err != nil {
			return err
		}
		codes, err := helpers.ProjectPermissionCodes(projectID, request)
		if err != nil {
			return err
		}
		ids, err := rolehelpers.ResolveTenantPermissionIDs(tx, request.TenantID, codes, r.permissionReader)
		if err != nil {
			return err
		}
		if err := helpers.RequireFirstGrant(tx, request.TenantID, ids, r.grants); err != nil {
			return err
		}
		roleID, err := helpers.CreateDelegationRole(tx, request.TenantID, r.roles, r.personas)
		if err != nil {
			return err
		}
		if err := helpers.RecordFirstGrants(tx, request, projectID, roleID, execution, current.Generation, ids, r.receipts, r.grants); err != nil {
			return err
		}
		if err := helpers.AssignDelegationRole(tx, request, roleID, r.assignments, r.accounts); err != nil {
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
