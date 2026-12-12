package impl

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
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
	"grovehub/services/identity/internal/app/services/rbacprovision"
	"grovehub/services/identity/internal/app/services/rbacprovision/operations/provision/flows"
	"grovehub/services/identity/internal/app/services/rbacprovision/operations/provision/helpers"
	"grovehub/services/identity/internal/app/services/rbacprovision/operations/provision/strategies"
	rolehelpers "grovehub/services/identity/internal/app/services/role/helpers"
	"grovehub/services/identity/internal/app/transactions/advisorylock"
)

type Provisioner struct {
	locks             advisorylock.Locker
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

var _ strategies.ProvisionStrategy = (*Provisioner)(nil)

func New(locks advisorylock.Locker, administrators authority.AdministratorReader, features featurerepo.Repository, permissions permissionrepo.Repository, permissionCatalog permissionrepo.TenantCatalogReader, entitlements tenantfeaturerepo.Repository, roles rolerepo.ProvisioningRepository, personas rolepersonarepo.Repository, grants rolepermissionrepo.ProvisioningRepository, assignments accountrolerepo.ProvisioningRepository, accounts accountrepo.VersionWriter, accountLocks accountrepo.ProvisioningLocker, assignmentCount accountrolerepo.TenantCounter, roleCount rolerepo.TenantCounter, receipts receiptrepo.Repository, receiptReader receiptrepo.Reader) strategies.ProvisionStrategy {
	return &Provisioner{locks: locks, administrators: administrators, features: features, permissions: permissions, permissionCatalog: permissionCatalog, entitlements: entitlements, roles: roles, personas: personas, grants: grants, assignments: assignments, accounts: accounts, accountLocks: accountLocks, assignmentCount: assignmentCount, roleCount: roleCount, receipts: receipts, receiptReader: receiptReader}
}

func (p *Provisioner) ValidateDependencies() error {
	if utils.IsNull(p) || utils.IsNull(p.locks) || utils.IsNull(p.administrators) || utils.IsNull(p.features) || utils.IsNull(p.permissions) || utils.IsNull(p.permissionCatalog) || utils.IsNull(p.entitlements) || utils.IsNull(p.roles) || utils.IsNull(p.personas) || utils.IsNull(p.grants) || utils.IsNull(p.assignments) || utils.IsNull(p.accounts) || utils.IsNull(p.accountLocks) || utils.IsNull(p.assignmentCount) || utils.IsNull(p.roleCount) || utils.IsNull(p.receipts) || utils.IsNull(p.receiptReader) {
		return rbacprovision.ErrInvalid
	}
	return nil
}

func (p *Provisioner) Lock(ctx context.Context, _ *flows.Provision) corepipeline.Outcome[rbacprovision.Result] {
	if err := p.locks.GlobalExclusive(ctx); err != nil {
		return corepipeline.Fail[rbacprovision.Result](err)
	}
	if err := p.locks.RBACProvision(ctx); err != nil {
		return corepipeline.Fail[rbacprovision.Result](err)
	}
	return corepipeline.Next[rbacprovision.Result]()
}

func (p *Provisioner) RequireUnprovisioned(ctx context.Context, state *flows.Provision) corepipeline.Outcome[rbacprovision.Result] {
	if err := helpers.RequireUnprovisioned(ctx, state.Manifest, p.accountLocks, p.assignmentCount, p.roleCount, p.receiptReader); err != nil {
		return corepipeline.Fail[rbacprovision.Result](err)
	}
	return corepipeline.Next[rbacprovision.Result]()
}

func (p *Provisioner) RegisterCatalog(ctx context.Context, state *flows.Provision) corepipeline.Outcome[rbacprovision.Result] {
	if err := helpers.RegisterCatalog(ctx, state.Manifest, p.features, p.permissions, p.entitlements); err != nil {
		return corepipeline.Fail[rbacprovision.Result](err)
	}
	return corepipeline.Next[rbacprovision.Result]()
}

func (p *Provisioner) ResolvePermissions(ctx context.Context, state *flows.Provision) corepipeline.Outcome[rbacprovision.Result] {
	ids, err := rolehelpers.ResolvePermissionIDs(ctx, state.Manifest.Permissions, p.permissionCatalog)
	if err != nil {
		return corepipeline.Fail[rbacprovision.Result](err)
	}
	state.PermissionIDs = ids
	return corepipeline.Next[rbacprovision.Result]()
}

func (p *Provisioner) CreateRole(ctx context.Context, state *flows.Provision) corepipeline.Outcome[rbacprovision.Result] {
	roleID, err := helpers.CreateRole(ctx, state.Manifest, state.Operator, state.PermissionIDs, p.roles, p.personas, p.grants)
	if err != nil {
		return corepipeline.Fail[rbacprovision.Result](err)
	}
	state.RoleID = roleID
	return corepipeline.Next[rbacprovision.Result]()
}

func (p *Provisioner) AssignAdministrators(ctx context.Context, state *flows.Provision) corepipeline.Outcome[rbacprovision.Result] {
	if err := helpers.AssignAdministrators(ctx, state.Manifest, state.Operator, state.RoleID, p.assignments, p.accounts); err != nil {
		return corepipeline.Fail[rbacprovision.Result](err)
	}
	return corepipeline.Next[rbacprovision.Result]()
}

func (p *Provisioner) VerifyAdministrators(ctx context.Context, state *flows.Provision) corepipeline.Outcome[rbacprovision.Result] {
	count, err := p.administrators.Count(ctx, state.Manifest.TenantID)
	if err != nil {
		return corepipeline.Fail[rbacprovision.Result](err)
	}
	if utils.IsNotEqual(count, int64(len(state.Manifest.Administrators))) {
		return corepipeline.Fail[rbacprovision.Result](rbacprovision.ErrInvalid)
	}
	return corepipeline.Next[rbacprovision.Result]()
}

func (p *Provisioner) WriteReceipt(ctx context.Context, state *flows.Provision) corepipeline.Outcome[rbacprovision.Result] {
	result, err := helpers.WriteReceipt(ctx, state.Manifest, state.Operator, state.Digest, state.RoleID, len(state.PermissionIDs), p.receipts)
	if err != nil {
		return corepipeline.Fail[rbacprovision.Result](err)
	}
	return corepipeline.Return(result, false)
}
