package impl

import (
	"context"
	"strings"

	"gorm.io/gorm"

	coredb "grovehub/libs/core/database"
	coreid "grovehub/libs/core/id"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/repository/authority"
	"grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/repository/projectcatalog/constants"
	rolehelpers "grovehub/services/identity/internal/app/repository/role/helpers"
	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate"
	"grovehub/services/identity/internal/app/services/projectcatalog/operations/prepare"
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
	projectID, err := prepare.OwnerFor(ctx, projectcatalog.ProvisionCapability)
	if err != nil {
		return projectcatalog.ProvisionResult{}, err
	}
	request, err = prepare.Provision(projectID, request)
	if err != nil {
		return projectcatalog.ProvisionResult{}, err
	}
	if utils.IsNull(r) || utils.IsNull(r.db) {
		return projectcatalog.ProvisionResult{}, coredb.ErrMissingDatabase
	}
	if utils.IsNull(r.lookup) || utils.IsNull(r.locker) || utils.IsNull(r.authorization) || coredb.TransactionActive(ctx) {
		return projectcatalog.ProvisionResult{}, scope.ErrDenied
	}
	execution, _ := scope.From(ctx)
	ctx = session.WithTenantStateLookup(ctx, r.lookup)
	state, err := session.ResolveTenantState(ctx, request.TenantID)
	if err != nil || !state.Active || utils.IsNotEqual(state.ProjectID, projectID) {
		return projectcatalog.ProvisionResult{}, scope.ErrDenied
	}
	var result projectcatalog.ProvisionResult
	err = r.locker.Run(ctx, request.TenantID, func(tx context.Context) error {
		current, err := session.ResolveTenantState(tx, request.TenantID)
		if err != nil || !current.Active || utils.IsNotEqual(current.ProjectID, projectID) || utils.IsNotEqual(current.Generation, state.Generation) {
			return scope.ErrDenied
		}
		db := coredb.TransactionDB(tx, r.db)
		if err := r.checkAdministrator(tx, db, request); err != nil {
			return err
		}
		codes := make([]permission.Code, 0, len(request.Permissions))
		for _, code := range request.Permissions {
			if utils.IsNotEqual(permission.ProjectCodeOwner(code), projectID) {
				return scope.ErrDenied
			}
			codes = append(codes, permission.Code(code))
		}
		ids, err := rolehelpers.ResolveTenantPermissionIDs(tx, db, request.TenantID, codes)
		if err != nil {
			return err
		}
		for _, id := range ids {
			var exists bool
			if err := db.Raw(constants.ExistingGrant, request.TenantID, id).Scan(&exists).Error; err != nil {
				return err
			}
			if exists {
				return projectcatalog.ErrConflict
			}
		}
		roleID, err := coreid.NewUUIDv7()
		if err != nil {
			return err
		}
		name := "Project permission delegation " + roleID
		if err := db.Exec(constants.InsertProvisionRole, roleID, request.TenantID, name, strings.ToLower(name), strings.ToLower(name)).Error; err != nil {
			return err
		}
		if err := db.Exec(constants.InsertProvisionPersona, request.TenantID, roleID).Error; err != nil {
			return err
		}
		for _, id := range ids {
			receipt := db.Exec(constants.InsertProvisionReceipt, request.TenantID, projectID, id,
				request.AccountID, roleID, execution.WorkloadID, request.AccountVersion, current.Generation)
			if receipt.Error != nil {
				return receipt.Error
			}
			if utils.IsNotEqual(receipt.RowsAffected, 1) {
				return projectcatalog.ErrConflict
			}
			if err := db.Exec(constants.InsertProvisionGrant, request.TenantID, roleID, id).Error; err != nil {
				return err
			}
		}
		if err := db.Exec(constants.InsertProvisionAssignment, request.TenantID, request.AccountID, roleID).Error; err != nil {
			return err
		}
		advance := db.Exec(constants.AdvanceProvisionAccount, request.TenantID, request.AccountID, request.AccountVersion)
		if advance.Error != nil {
			return advance.Error
		}
		if utils.IsNotEqual(advance.RowsAffected, 1) {
			return projectcatalog.ErrConflict
		}
		after, err := r.authorization.LoadSnapshot(tx, request.TenantID, request.AccountID)
		if err != nil {
			return err
		}
		for _, code := range append(permission.AdministratorRecoveryCapabilities(), codes...) {
			if !evaluate.AllowedFor(request.AccountID, request.TenantID, code, after) {
				return scope.ErrDenied
			}
		}
		result = projectcatalog.ProvisionResult{RoleID: roleID, AccountVersion: request.AccountVersion + 1, PermissionsGranted: len(ids)}
		return nil
	})
	if err != nil {
		return projectcatalog.ProvisionResult{}, err
	}
	return result, nil
}
