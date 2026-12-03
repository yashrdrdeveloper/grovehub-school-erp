package impl

import (
	coredatabase "grovehub/libs/core/database"
	projectcatalogclient "grovehub/services/identity/client/projectcatalog"
	producerimpl "grovehub/services/identity/internal/app/events/producers/approval/impl"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	accountimpl "grovehub/services/identity/internal/app/repository/account/impl"
	accountrolerepo "grovehub/services/identity/internal/app/repository/accountrole"
	accountroleimpl "grovehub/services/identity/internal/app/repository/accountrole/impl"
	approvalrepo "grovehub/services/identity/internal/app/repository/approval"
	approvalimpl "grovehub/services/identity/internal/app/repository/approval/impl"
	"grovehub/services/identity/internal/app/repository/approvalpolicy"
	policyimpl "grovehub/services/identity/internal/app/repository/approvalpolicy/impl"
	"grovehub/services/identity/internal/app/repository/authority"
	authorityimpl "grovehub/services/identity/internal/app/repository/authority/impl"
	authorizationrepo "grovehub/services/identity/internal/app/repository/authorization"
	authorizationimpl "grovehub/services/identity/internal/app/repository/authorization/impl"
	"grovehub/services/identity/internal/app/repository/capability"
	capabilityimpl "grovehub/services/identity/internal/app/repository/capability/impl"
	credentialrepo "grovehub/services/identity/internal/app/repository/credential"
	credentialimpl "grovehub/services/identity/internal/app/repository/credential/impl"
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation"
	invitationimpl "grovehub/services/identity/internal/app/repository/invitation/impl"
	passwordtokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	passwordtokenimpl "grovehub/services/identity/internal/app/repository/passwordtoken/impl"
	projectcatalogrepo "grovehub/services/identity/internal/app/repository/projectcatalog"
	projectcatalogimpl "grovehub/services/identity/internal/app/repository/projectcatalog/impl"
	provisionimpl "grovehub/services/identity/internal/app/repository/rbacprovision/impl"
	registryrepo "grovehub/services/identity/internal/app/repository/registry"
	registryimpl "grovehub/services/identity/internal/app/repository/registry/impl"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	roleimpl "grovehub/services/identity/internal/app/repository/role/impl"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	sessionimpl "grovehub/services/identity/internal/app/repository/session/impl"
)

type repositories struct {
	accountRoles     accountrolerepo.Repository
	approval         approvalrepo.Repository
	approvalReads    approvalrepo.Reader
	authority        authority.Locker
	accounts         accountrepo.Repository
	authorization    authorizationrepo.Repository
	registry         registryrepo.Repository
	roles            rolerepo.Repository
	credentials      credentialrepo.Repository
	sessions         sessionrepo.Repository
	sessionAccess    sessionrepo.AccessReader
	tokens           passwordtokenrepo.Repository
	mail             invitationrepo.Repository
	unit             coredatabase.UnitOfWork
	registration     accountrepo.RegistrationWriter
	setup            accountrepo.SetupWriter
	metadata         accountrepo.MetadataWriter
	status           accountrepo.StatusWriter
	readiness        approvalpolicy.Readiness
	capabilities     capability.Reader
	cooldown         invitationrepo.CooldownReader
	catalog          rolerepo.CatalogReader
	draftInspector   rolerepo.DraftInspector
	draftWriter      rolerepo.DraftPermissionWriter
	roleLifecycle    rolerepo.LifecycleWriter
	assignmentWriter accountrolerepo.Writer
	administrator    authority.AdministratorReader
	projectCatalog   projectcatalogrepo.Repository
	projectLifecycle projectcatalogclient.Lifecycle
	projectProvision projectcatalogclient.Provisioner
}

func (b *builder) newRepository() repositories {
	locker := authorityimpl.New(b.db)
	roles := roleimpl.New(b.db)
	accountRoles := accountroleimpl.New(b.db)
	snapshots := authorizationimpl.New(b.db)
	administrators := authorityimpl.NewAdministratorReader(b.db)

	return repositories{
		accountRoles:     accountRoles,
		approval:         approvalimpl.New(b.db, producerimpl.New(b.audit)),
		approvalReads:    approvalimpl.NewReader(b.db),
		authority:        locker,
		accounts:         accountimpl.New(b.db),
		authorization:    snapshots,
		registry:         registryimpl.New(b.db),
		roles:            roles,
		credentials:      credentialimpl.New(b.db),
		sessions:         sessionimpl.New(b.db),
		sessionAccess:    sessionimpl.NewAccessReader(b.db),
		tokens:           passwordtokenimpl.New(b.db),
		mail:             invitationimpl.New(b.db, b.audit),
		unit:             coredatabase.NewUnitOfWork(b.db),
		registration:     accountimpl.NewRegistrationWriter(b.db),
		setup:            accountimpl.NewSetupWriter(b.db),
		metadata:         accountimpl.NewMetadataWriter(b.db),
		status:           accountimpl.NewStatusWriter(b.db),
		readiness:        policyimpl.NewReadiness(b.db, locker, provisionimpl.NewReadiness(b.db), administrators),
		capabilities:     capabilityimpl.New(b.db),
		cooldown:         invitationimpl.NewCooldownReader(b.db),
		catalog:          roleimpl.NewCatalogReader(b.db),
		draftInspector:   roleimpl.NewDraftInspector(b.db),
		draftWriter:      roleimpl.NewDraftWriter(b.db, locker, roles),
		roleLifecycle:    roleimpl.NewLifecycleWriter(b.db, locker, roles),
		assignmentWriter: accountroleimpl.NewWriter(b.db, locker, accountRoles),
		administrator:    administrators,
		projectCatalog:   projectcatalogimpl.New(b.db),
		projectLifecycle: projectcatalogimpl.NewLifecycle(b.db, b.tenantState, locker),
		projectProvision: projectcatalogimpl.NewProvisioner(b.db, b.tenantState, locker, snapshots),
	}
}
