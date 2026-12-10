package impl

import (
	"context"

	"gorm.io/gorm"

	coredb "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	accountrolerepo "grovehub/services/identity/internal/app/repository/accountrole"
	featurerepo "grovehub/services/identity/internal/app/repository/feature"
	permissionrepo "grovehub/services/identity/internal/app/repository/permission"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	rolepermissionrepo "grovehub/services/identity/internal/app/repository/rolepermission"
	rolepersonarepo "grovehub/services/identity/internal/app/repository/rolepersona"
	tenantfeaturerepo "grovehub/services/identity/internal/app/repository/tenantfeature"
	receiptrepo "grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	authorityqueries "grovehub/services/identity/internal/app/services/authorization/authority/constants/query"
	"grovehub/services/identity/internal/app/services/rbacprovision"
	provisioncontract "grovehub/services/identity/internal/app/services/rbacprovision/operations/provision"
	rbacprovisionqueries "grovehub/services/identity/internal/app/services/rbacprovision/operations/provision/constants/query"
	"grovehub/services/identity/internal/app/services/rbacprovision/operations/provision/helpers"
	rolehelpers "grovehub/services/identity/internal/app/services/role/helpers"
)

type repository struct {
	db                *gorm.DB
	administrators    authority.AdministratorReader
	features          featurerepo.Repository
	permissions       permissionrepo.Repository
	permissionCatalog permissionrepo.TenantCatalogReader
	entitlements      tenantfeaturerepo.Repository
	roles             rolerepo.ProvisioningRepository
	personas          rolepersonarepo.Repository
	grants            rolepermissionrepo.ProvisioningRepository
	assignments       accountrolerepo.ProvisioningRepository
	accounts          accountrepo.VersionWriter
	accountLocks      accountrepo.ProvisioningLocker
	assignmentCount   accountrolerepo.TenantCounter
	roleCount         rolerepo.TenantCounter
	receipts          receiptrepo.Repository
	receiptReader     receiptrepo.Reader
}

var _ provisioncontract.Operation = (*repository)(nil)

func New(db *gorm.DB, administrators authority.AdministratorReader, features featurerepo.Repository, permissions permissionrepo.Repository, permissionCatalog permissionrepo.TenantCatalogReader, entitlements tenantfeaturerepo.Repository, roles rolerepo.ProvisioningRepository, personas rolepersonarepo.Repository, grants rolepermissionrepo.ProvisioningRepository, assignments accountrolerepo.ProvisioningRepository, accounts accountrepo.VersionWriter, accountLocks accountrepo.ProvisioningLocker, assignmentCount accountrolerepo.TenantCounter, roleCount rolerepo.TenantCounter, receipts receiptrepo.Repository, receiptReader receiptrepo.Reader) provisioncontract.Operation {
	return &repository{db: db, administrators: administrators, features: features, permissions: permissions, permissionCatalog: permissionCatalog, entitlements: entitlements, roles: roles, personas: personas, grants: grants, assignments: assignments, accounts: accounts, accountLocks: accountLocks, assignmentCount: assignmentCount, roleCount: roleCount, receipts: receipts, receiptReader: receiptReader}
}

func (r *repository) Apply(ctx context.Context, m rbacprovision.Manifest, operator, digest string) (rbacprovision.Result, error) {
	if err := validate(m, operator, digest); err != nil {
		return rbacprovision.Result{}, err
	}
	if utils.IsNull(ctx) || utils.IsNull(r) || utils.IsNull(r.db) {
		return rbacprovision.Result{}, coredb.ErrMissingDatabase
	}
	if utils.IsNull(r.administrators) || utils.IsNull(r.features) || utils.IsNull(r.permissions) || utils.IsNull(r.permissionCatalog) || utils.IsNull(r.entitlements) || utils.IsNull(r.roles) || utils.IsNull(r.personas) || utils.IsNull(r.grants) || utils.IsNull(r.assignments) || utils.IsNull(r.accounts) || utils.IsNull(r.accountLocks) || utils.IsNull(r.assignmentCount) || utils.IsNull(r.roleCount) || utils.IsNull(r.receipts) || utils.IsNull(r.receiptReader) {
		return rbacprovision.Result{}, rbacprovision.ErrInvalid
	}
	if coredb.TransactionActive(ctx) {
		return rbacprovision.Result{}, rbacprovision.ErrConflict
	}
	var result rbacprovision.Result
	err := coredb.RunTransaction(ctx, r.db, func(tx context.Context) error {
		db := coredb.TransactionDB(tx, r.db)
		if err := db.Exec(authorityqueries.LockGlobalExclusive).Error; err != nil {
			return err
		}
		if err := db.Exec(rbacprovisionqueries.Lock).Error; err != nil {
			return err
		}
		if err := helpers.RequireUnprovisioned(tx, m, r.accountLocks, r.assignmentCount, r.roleCount, r.receiptReader); err != nil {
			return err
		}
		if err := helpers.RegisterCatalog(tx, m, r.features, r.permissions, r.entitlements); err != nil {
			return err
		}
		ids, err := rolehelpers.ResolvePermissionIDs(tx, m.Permissions, r.permissionCatalog)
		if err != nil {
			return err
		}
		roleID, err := helpers.CreateRole(tx, m, operator, ids, r.roles, r.personas, r.grants)
		if err != nil {
			return err
		}
		if err := helpers.AssignAdministrators(tx, m, operator, roleID, r.assignments, r.accounts); err != nil {
			return err
		}
		count, err := r.administrators.Count(tx, m.TenantID)
		if err != nil {
			return err
		}
		if utils.IsNotEqual(count, int64(len(m.Administrators))) {
			return rbacprovision.ErrInvalid
		}
		result, err = helpers.WriteReceipt(tx, m, operator, digest, roleID, len(ids), r.receipts)
		return err
	})
	if err != nil {
		return rbacprovision.Result{}, err
	}
	return result, nil
}
