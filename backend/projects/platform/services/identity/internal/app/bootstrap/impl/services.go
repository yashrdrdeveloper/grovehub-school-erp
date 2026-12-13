package impl

import (
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	accountbootstrap "grovehub/services/identity/internal/app/bootstrap/account"
	accountrolebootstrap "grovehub/services/identity/internal/app/bootstrap/accountrole"
	approvalbootstrap "grovehub/services/identity/internal/app/bootstrap/approval"
	authbootstrap "grovehub/services/identity/internal/app/bootstrap/authentication"
	authorizationbootstrap "grovehub/services/identity/internal/app/bootstrap/authorization"
	capabilityimpl "grovehub/services/identity/internal/app/bootstrap/capability"
	registrybootstrap "grovehub/services/identity/internal/app/bootstrap/registry"
	rolebootstrap "grovehub/services/identity/internal/app/bootstrap/role"
	"grovehub/services/identity/internal/app/config"
	accountmetadataevent "grovehub/services/identity/internal/app/events/producers/accountmetadata/impl"
	accountmetadataoperation "grovehub/services/identity/internal/app/events/producers/accountmetadata/operations/changed/impl"
	approvalproducer "grovehub/services/identity/internal/app/events/producers/approval/impl"
	approvaloperation "grovehub/services/identity/internal/app/events/producers/approval/operations/changed/impl"
	authenticationevent "grovehub/services/identity/internal/app/events/producers/authentication/impl"
	registrationproducer "grovehub/services/identity/internal/app/events/producers/registration/impl"
	registrationoperation "grovehub/services/identity/internal/app/events/producers/registration/operations/changed/impl"
	resourceproducer "grovehub/services/identity/internal/app/events/producers/resource/impl"
	resourceoperation "grovehub/services/identity/internal/app/events/producers/resource/operations/changed/impl"
	metadataproducer "grovehub/services/identity/internal/app/events/producers/rolemetadata/impl"
	metadataoperation "grovehub/services/identity/internal/app/events/producers/rolemetadata/operations/changed/impl"
	mapper "grovehub/services/identity/internal/app/mappers/account/impl"
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval/impl"
	accountimpl "grovehub/services/identity/internal/app/repository/account/impl"
	account "grovehub/services/identity/internal/app/services/account"
	rolescontract "grovehub/services/identity/internal/app/services/account/operations/roles"
	catalog "grovehub/services/identity/internal/app/services/account/operations/roles/impl"
	eligibilityimpl "grovehub/services/identity/internal/app/services/account/operations/setup/eligibility/impl"
	"grovehub/services/identity/internal/app/services/accountrole"
	"grovehub/services/identity/internal/app/services/approval"
	cutoverimpl "grovehub/services/identity/internal/app/services/approval/operations/cutover/impl"
	auth "grovehub/services/identity/internal/app/services/authentication"
	authorization "grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/capability"
	credentialimpl "grovehub/services/identity/internal/app/services/credential/impl"
	invitation "grovehub/services/identity/internal/app/services/registration/operations/invitation"
	invitationimpl "grovehub/services/identity/internal/app/services/registration/operations/invitation/impl"
	registry "grovehub/services/identity/internal/app/services/registry"
	role "grovehub/services/identity/internal/app/services/role"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
	routepolicyimpl "grovehub/services/identity/internal/app/services/security/operations/routepolicy/impl"
	validator "grovehub/services/identity/internal/app/validators/account/impl"
)

type serviceGraph struct {
	capabilities      capability.Service
	accountRoles      accountrole.Service
	approvalReads     approval.Reader
	approvalMutations approval.Service
	approvalExecutor  approval.Executor
	account           account.Service
	authorization     authorization.Service
	policy            routepolicy.Authorizer
	catalog           rolescontract.Operation
	registry          registry.Service
	roles             role.Service
	auth              auth.Service
	worker            invitation.WorkerRunner
}

func (b *builder) newServices(repositories repositories, cfg config.Config) (serviceGraph, error) {
	credentials := credentialimpl.New(repositories.credentials)
	invitations := invitationimpl.New(repositories.tokens, repositories.mail, cfg, repositories.unit, b.audit)
	accountEvents := b.newEvents()
	approvalEvents := approvalproducer.New(approvaloperation.New(b.audit, approvalmapper.New()))
	resourceEvents := resourceproducer.New(resourceoperation.New(b.audit))

	reader := repositories.accounts
	accountValidator := validator.New()
	accountMapper := mapper.New()

	worker := invitationimpl.NewWorker(invitation.WorkerDependencies{
		Repository:  repositories.mail,
		Accounts:    reader,
		Tokens:      repositories.tokens,
		Locker:      repositories.authority,
		Assignments: repositories.accountRoles,
		Snapshots:   repositories.authorization,
		Client:      b.integration,
		Config:      cfg,
		TenantState: b.tenantState,
		Unit:        repositories.unit,
		Audit:       b.audit,
	})

	if utils.IsNull(repositories.authorization) || utils.IsNull(repositories.authority) || utils.IsNull(repositories.administrator) {
		return serviceGraph{}, authorization.ErrUnavailable
	}
	authorizer := authorizationbootstrap.New(repositories.authorization)
	gate := cutoverimpl.New(b.tenantState)
	policy := routepolicyimpl.NewWithExecution(authorizer, gate, session.ActiveTenantCheck(b.tenantState))
	readiness := repositories.readiness
	proofs := eligibilityimpl.NewProofGuard(reader, repositories.tokens, repositories.authority, readiness, repositories.accountRoles, repositories.authorization)
	approved := invitationimpl.NewApproved(reader, repositories.accountRoles, repositories.authorization, invitations)
	accounts, err := accountbootstrap.New(accountbootstrap.Dependencies{
		Accounts:             reader,
		RegistrationAccounts: repositories.accounts,
		RegistrationReceipts: repositories.registrationReceipts,
		Setup:                repositories.setup,
		Metadata:             repositories.metadata,
		Assignments:          repositories.accountRoles,
		Snapshots:            repositories.authorization,
		Tokens:               repositories.tokens,
		Locker:               repositories.authority,
		Readiness:            readiness,
		Cooldown:             repositories.cooldown,
		Foundation:           b.foundationClient,
		Credentials:          credentials,
		Authorizer:           authorizer,
		Policy:               policy,
		Gate:                 gate,
		Invitations:          approved,
		Proofs:               proofs,
		Mapper:               accountMapper,
		Validator:            accountValidator,
		Events:               accountEvents,
		RegistrationEvents:   registrationproducer.New(registrationoperation.New(b.audit)),
		MetadataEvents:       accountmetadataevent.New(accountmetadataoperation.New(b.audit, mapper.New())),
	})
	if err != nil {
		return serviceGraph{}, err
	}
	authentication, err := authbootstrap.New(authbootstrap.Dependencies{
		Accounts:    repositories.accounts,
		Tokens:      repositories.tokens,
		Sessions:    repositories.sessions,
		Locker:      repositories.authority,
		Unit:        repositories.unit,
		Credentials: credentials,
		Invitations: invitations,
		Mapper:      accountMapper,
		Audit:       authenticationevent.New(b.audit),
		SetupProofs: proofs,
	})
	if err != nil {
		return serviceGraph{}, err
	}
	approvalMutations, err := approvalbootstrap.New(approvalbootstrap.Dependencies{
		Repository:  repositories.approval,
		Locker:      repositories.authority,
		Authorizer:  authorizer,
		Snapshots:   repositories.authorization,
		Accounts:    reader,
		Roles:       repositories.roles,
		Assignments: repositories.accountRoles,
		Steps:       repositories.approvalSteps,
		Decisions:   repositories.approvalDecisions,
		Events:      approvalEvents,
	})
	if err != nil {
		return serviceGraph{}, err
	}
	approvalExecutor, err := approvalbootstrap.NewExecutor(approvalbootstrap.ExecutorDependencies{
		Repository:              repositories.approval,
		Locker:                  repositories.authority,
		Administrator:           repositories.administrator,
		Readiness:               readiness,
		Authorizer:              authorizer,
		Snapshots:               repositories.authorization,
		Accounts:                reader,
		Roles:                   repositories.roles,
		Assignments:             repositories.accountRoles,
		Status:                  repositories.status,
		Sessions:                repositories.sessions,
		RoleLifecycle:           repositories.roleLifecycle,
		RoleGrants:              repositories.roleGrants,
		PermissionVersionWriter: repositories.permissionVersionWriter,
		AccountAssignmentLock:   repositories.accountAssignmentLock,
		RoleCandidateLock:       repositories.roleCandidateLock,
		RoleStates:              repositories.roleStates,
		RoleAssignmentCounter:   repositories.roleAssignmentCounter,
		TenantFeatures:          repositories.tenantFeatures,
		AccountVersionWriter:    accountimpl.NewVersionWriter(b.db),
		AssignmentRows:          repositories.assignmentWriter,
		TenantPermissions:       repositories.permissionCatalog,
		Mapper:                  accountMapper,
		Events:                  accountEvents,
		ApprovalEvents:          approvalEvents,
		Audit:                   resourceEvents,
		Invitations:             approved,
		Gate:                    gate,
	})
	if err != nil {
		return serviceGraph{}, err
	}
	approvalReads, err := approvalbootstrap.NewReader(repositories.approvalReads, repositories.approval, repositories.authority, repositories.authorization)
	if err != nil {
		return serviceGraph{}, err
	}
	return serviceGraph{
		capabilities:      capabilityimpl.New(repositories.capabilities, repositories.authority, authorizer, gate),
		approvalExecutor:  approvalExecutor,
		accountRoles:      accountrolebootstrap.New(repositories.accountRoles, authorizer),
		approvalReads:     approvalReads,
		approvalMutations: approvalMutations,
		account:           accounts,
		auth:              authentication,
		worker:            worker,
		policy:            policy,
		catalog:           catalog.New(repositories.catalog, policy),
		authorization:     authorizer,
		registry:          registrybootstrap.New(repositories.features, repositories.permissions, repositories.globalGuard),
		roles: rolebootstrap.New(rolebootstrap.Dependencies{
			Repository:  repositories.roles,
			Personas:    repositories.rolePersonas,
			Authorizer:  authorizer,
			Locker:      repositories.authority,
			States:      repositories.roleStates,
			Assignments: repositories.roleAssignmentCounter,
			Recorder:    metadataproducer.New(metadataoperation.New(b.audit)),
		}),
	}, nil
}
