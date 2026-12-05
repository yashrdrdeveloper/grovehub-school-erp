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
	accountprotected "grovehub/services/identity/internal/app/controller/account/protected"
	accountmetadataevent "grovehub/services/identity/internal/app/events/producers/accountmetadata/impl"
	authenticationevent "grovehub/services/identity/internal/app/events/producers/authentication/impl"
	registrationproducer "grovehub/services/identity/internal/app/events/producers/registration/impl"
	resourceproducer "grovehub/services/identity/internal/app/events/producers/resource/impl"
	metadataproducer "grovehub/services/identity/internal/app/events/producers/rolemetadata/impl"
	mapper "grovehub/services/identity/internal/app/mappers/account/impl"
	account "grovehub/services/identity/internal/app/services/account"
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
	catalog           accountprotected.RoleCatalog
	registry          registry.Service
	roles             role.Service
	auth              auth.Service
	worker            invitation.WorkerRunner
}

func (b *builder) newServices(repositories repositories, cfg config.Config) (serviceGraph, error) {
	credentials := credentialimpl.New(repositories.credentials)
	invitations := invitationimpl.New(repositories.tokens, repositories.mail, cfg)
	accountEvents := b.newEvents()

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
		Accounts:           reader,
		Registration:       repositories.registration,
		Setup:              repositories.setup,
		Metadata:           repositories.metadata,
		Assignments:        repositories.accountRoles,
		Snapshots:          repositories.authorization,
		Tokens:             repositories.tokens,
		Locker:             repositories.authority,
		Readiness:          readiness,
		Cooldown:           repositories.cooldown,
		Foundation:         b.foundation,
		Credentials:        credentials,
		Authorizer:         authorizer,
		Policy:             policy,
		Gate:               gate,
		Invitations:        approved,
		Proofs:             proofs,
		Mapper:             accountMapper,
		Validator:          accountValidator,
		Events:             accountEvents,
		RegistrationEvents: registrationproducer.New(b.audit),
		MetadataEvents:     accountmetadataevent.New(b.audit),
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
	})
	if err != nil {
		return serviceGraph{}, err
	}
	approvalExecutor, err := approvalbootstrap.NewExecutor(approvalbootstrap.ExecutorDependencies{
		Repository:       repositories.approval,
		Locker:           repositories.authority,
		Administrator:    repositories.administrator,
		Readiness:        readiness,
		Authorizer:       authorizer,
		Snapshots:        repositories.authorization,
		Accounts:         reader,
		Roles:            repositories.roles,
		Assignments:      repositories.accountRoles,
		Status:           repositories.status,
		Sessions:         repositories.sessions,
		RoleLifecycle:    repositories.roleLifecycle,
		Permissions:      repositories.draftWriter,
		AssignmentWriter: repositories.assignmentWriter,
		Mapper:           accountMapper,
		Events:           accountEvents,
		Audit:            resourceproducer.New(b.audit),
		Invitations:      approved,
		Gate:             gate,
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
		registry:          registrybootstrap.New(repositories.registry),
		roles: rolebootstrap.New(rolebootstrap.Dependencies{
			Repository: repositories.roles,
			Authorizer: authorizer,
			Locker:     repositories.authority,
			Inspector:  repositories.draftInspector,
			Recorder:   metadataproducer.New(b.audit),
		}),
	}, nil
}
