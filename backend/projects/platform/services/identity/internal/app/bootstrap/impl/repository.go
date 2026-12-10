package impl

import (
	coredatabase "grovehub/libs/core/database"
	projectcatalogclient "grovehub/services/identity/client/projectcatalog"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	accountimpl "grovehub/services/identity/internal/app/repository/account/impl"
	accountrolerepo "grovehub/services/identity/internal/app/repository/accountrole"
	accountroleimpl "grovehub/services/identity/internal/app/repository/accountrole/impl"
	approvaldecisionrepo "grovehub/services/identity/internal/app/repository/approvaldecision"
	approvaldecisionimpl "grovehub/services/identity/internal/app/repository/approvaldecision/impl"
	approvalrepo "grovehub/services/identity/internal/app/repository/approvalrequest"
	approvalimpl "grovehub/services/identity/internal/app/repository/approvalrequest/impl"
	approvalsteprepo "grovehub/services/identity/internal/app/repository/approvalrequeststep"
	approvalstepimpl "grovehub/services/identity/internal/app/repository/approvalrequeststep/impl"
	featurerepo "grovehub/services/identity/internal/app/repository/feature"
	featureimpl "grovehub/services/identity/internal/app/repository/feature/impl"
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation"
	invitationimpl "grovehub/services/identity/internal/app/repository/invitation/impl"
	credentialrepo "grovehub/services/identity/internal/app/repository/passwordcredential"
	credentialimpl "grovehub/services/identity/internal/app/repository/passwordcredential/impl"
	passwordtokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	passwordtokenimpl "grovehub/services/identity/internal/app/repository/passwordtoken/impl"
	permissionrepo "grovehub/services/identity/internal/app/repository/permission"
	permissionimpl "grovehub/services/identity/internal/app/repository/permission/impl"
	projectreceiptimpl "grovehub/services/identity/internal/app/repository/projectpermissionprovisionreceipt/impl"
	registrationreceiptrepo "grovehub/services/identity/internal/app/repository/registrationreceipt"
	registrationreceiptimpl "grovehub/services/identity/internal/app/repository/registrationreceipt/impl"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	roleimpl "grovehub/services/identity/internal/app/repository/role/impl"
	rolepermissionrepo "grovehub/services/identity/internal/app/repository/rolepermission"
	rolepermissionimpl "grovehub/services/identity/internal/app/repository/rolepermission/impl"
	rolepersonarepo "grovehub/services/identity/internal/app/repository/rolepersona"
	rolepersonaimpl "grovehub/services/identity/internal/app/repository/rolepersona/impl"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	sessionimpl "grovehub/services/identity/internal/app/repository/session/impl"
	tenantfeaturerepo "grovehub/services/identity/internal/app/repository/tenantfeature"
	tenantfeatureimpl "grovehub/services/identity/internal/app/repository/tenantfeature/impl"
	tenantrbacreceiptimpl "grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt/impl"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	policyimpl "grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision/impl"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	authorityimpl "grovehub/services/identity/internal/app/services/authorization/authority/impl"
	authorizationrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	authorizationimpl "grovehub/services/identity/internal/app/services/authorization/readmodel/impl"
	"grovehub/services/identity/internal/app/services/capability/readmodel"
	capabilityimpl "grovehub/services/identity/internal/app/services/capability/readmodel/impl"
	projectcatalogrepo "grovehub/services/identity/internal/app/services/projectcatalog"
	projectcatalogimpl "grovehub/services/identity/internal/app/services/projectcatalog/impl"
	provisionreadinessimpl "grovehub/services/identity/internal/app/services/rbacprovision/readiness/impl"
	projectcatalogvalidatorimpl "grovehub/services/identity/internal/app/validators/projectcatalog/impl"
)

type repositories struct {
	accountRoles            accountrolerepo.Repository
	approval                approvalrepo.Repository
	approvalReads           approvalrepo.Reader
	approvalSteps           approvalsteprepo.Repository
	approvalDecisions       approvaldecisionrepo.Repository
	authority               authority.Locker
	accounts                accountrepo.Repository
	authorization           authorizationrepo.Repository
	features                featurerepo.Repository
	permissions             permissionrepo.Repository
	globalGuard             authority.GlobalGuard
	roles                   rolerepo.Repository
	rolePersonas            rolepersonarepo.Repository
	credentials             credentialrepo.Repository
	sessions                sessionrepo.Repository
	sessionAccess           sessionrepo.AccessReader
	tokens                  passwordtokenrepo.Repository
	mail                    invitationrepo.Repository
	unit                    coredatabase.UnitOfWork
	registrationReceipts    registrationreceiptrepo.Repository
	setup                   accountrepo.SetupWriter
	metadata                accountrepo.MetadataWriter
	status                  accountrepo.StatusWriter
	readiness               approvalpolicy.Readiness
	capabilities            capability.Reader
	cooldown                invitationrepo.CooldownReader
	catalog                 rolerepo.CatalogReader
	roleGrants              rolepermissionrepo.Repository
	permissionVersionWriter rolerepo.DraftPermissionVersionWriter
	roleLifecycle           rolerepo.LifecycleWriter
	roleStates              rolerepo.StateLocker
	roleAssignmentCounter   accountrolerepo.RoleAssignmentCounter
	tenantFeatures          tenantfeaturerepo.Reader
	assignmentWriter        accountrolerepo.AssignmentWriter
	accountAssignmentLock   accountrepo.AssignmentLocker
	roleCandidateLock       rolerepo.CandidateLocker
	permissionCatalog       permissionrepo.TenantCatalogReader
	administrator           authority.AdministratorReader
	projectCatalog          projectcatalogrepo.Repository
	projectLifecycle        projectcatalogclient.Lifecycle
	projectProvision        projectcatalogclient.Provisioner
}

func (b *builder) newRepository() repositories {
	locker := authorityimpl.New(b.db)
	roles := roleimpl.New(b.db)
	accountRoles := accountroleimpl.New(b.db)
	snapshots := authorizationimpl.New(b.db)
	administrators := authorityimpl.NewAdministratorReader(b.db)
	globalGuard := authorityimpl.NewGlobalGuard(b.db, administrators)
	projectCatalogValidator := projectcatalogvalidatorimpl.NewProjectCatalogValidator()

	return repositories{
		accountRoles:            accountRoles,
		approval:                approvalimpl.New(b.db),
		approvalReads:           approvalimpl.NewReader(b.db),
		approvalSteps:           approvalstepimpl.New(b.db),
		approvalDecisions:       approvaldecisionimpl.New(b.db),
		authority:               locker,
		accounts:                accountimpl.New(b.db),
		authorization:           snapshots,
		features:                featureimpl.New(b.db),
		permissions:             permissionimpl.New(b.db),
		globalGuard:             globalGuard,
		roles:                   roles,
		rolePersonas:            rolepersonaimpl.New(b.db),
		credentials:             credentialimpl.New(b.db),
		sessions:                sessionimpl.New(b.db),
		sessionAccess:           sessionimpl.NewAccessReader(b.db),
		tokens:                  passwordtokenimpl.New(b.db),
		mail:                    invitationimpl.New(b.db),
		unit:                    coredatabase.NewUnitOfWork(b.db),
		registrationReceipts:    registrationreceiptimpl.New(b.db),
		setup:                   accountimpl.NewSetupWriter(b.db),
		metadata:                accountimpl.NewMetadataWriter(b.db),
		status:                  accountimpl.NewStatusWriter(b.db),
		readiness:               policyimpl.NewReadiness(b.db, locker, provisionreadinessimpl.NewReadiness(tenantrbacreceiptimpl.NewReader(b.db)), administrators),
		capabilities:            capabilityimpl.New(b.db),
		cooldown:                invitationimpl.NewCooldownReader(b.db),
		catalog:                 roleimpl.NewCatalogReader(b.db),
		roleGrants:              rolepermissionimpl.New(b.db),
		permissionVersionWriter: roleimpl.NewDraftPermissionVersionWriter(b.db),
		roleLifecycle:           roleimpl.NewLifecycleWriter(b.db),
		roleStates:              roleimpl.NewStateLocker(b.db),
		roleAssignmentCounter:   accountroleimpl.NewRoleAssignmentCounter(b.db),
		tenantFeatures:          tenantfeatureimpl.NewReader(b.db),
		assignmentWriter:        accountroleimpl.NewAssignmentWriter(b.db),
		accountAssignmentLock:   accountimpl.NewAssignmentLocker(b.db),
		roleCandidateLock:       roleimpl.NewCandidateLocker(b.db),
		permissionCatalog:       permissionimpl.NewTenantCatalogReader(b.db),
		administrator:           administrators,
		projectCatalog:          projectcatalogimpl.New(b.db, projectCatalogValidator, featureimpl.NewProjectRepository(b.db), permissionimpl.NewProjectRepository(b.db)),
		projectLifecycle:        projectcatalogimpl.NewLifecycle(b.db, b.tenantState, locker, projectCatalogValidator, featureimpl.NewProjectLifecycleRepository(b.db), permissionimpl.NewProjectLifecycleRepository(b.db), tenantfeatureimpl.NewChangeRepository(b.db)),
		projectProvision:        projectcatalogimpl.NewProvisioner(b.db, b.tenantState, locker, snapshots, projectCatalogValidator, roleimpl.NewProvisioningRepository(b.db), rolepersonaimpl.New(b.db), rolepermissionimpl.NewProvisioningRepository(b.db), accountroleimpl.NewProvisioningRepository(b.db), accountimpl.NewVersionWriter(b.db), projectreceiptimpl.New(b.db), accountimpl.NewProvisioningLocker(b.db), accountroleimpl.NewAssignmentReader(b.db), permissionimpl.NewTenantCatalogReader(b.db)),
	}
}
