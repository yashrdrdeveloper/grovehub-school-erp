package impl

import (
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	approvalbootstrap "grovehub/services/identity/internal/app/bootstrap/approval"
	authbootstrap "grovehub/services/identity/internal/app/bootstrap/authentication"
	authorizationbootstrap "grovehub/services/identity/internal/app/bootstrap/authorization"
	capabilityimpl "grovehub/services/identity/internal/app/bootstrap/capability"
	registrationbootstrap "grovehub/services/identity/internal/app/bootstrap/registration"
	rolebootstrap "grovehub/services/identity/internal/app/bootstrap/role"
	"grovehub/services/identity/internal/app/config"
	accountmetadataevent "grovehub/services/identity/internal/app/events/producers/accountmetadata/impl"
	authenticationevent "grovehub/services/identity/internal/app/events/producers/authentication/impl"
	registrationproducer "grovehub/services/identity/internal/app/events/producers/registration/impl"
	metadataproducer "grovehub/services/identity/internal/app/events/producers/rolemetadata/impl"
	mapper "grovehub/services/identity/internal/app/mappers/account/impl"
	account "grovehub/services/identity/internal/app/services/account"
	accountimpl "grovehub/services/identity/internal/app/services/account/impl"
	getimpl "grovehub/services/identity/internal/app/services/account/operations/get/impl"
	catalog "grovehub/services/identity/internal/app/services/account/operations/roles"
	"grovehub/services/identity/internal/app/services/account/operations/search"
	searchimpl "grovehub/services/identity/internal/app/services/account/operations/search/strategies/impl"
	"grovehub/services/identity/internal/app/services/account/operations/setup/eligibility"
	setupimpl "grovehub/services/identity/internal/app/services/account/operations/setup/impl"
	setupstatusimpl "grovehub/services/identity/internal/app/services/account/operations/setupstatus/impl"
	updateimpl "grovehub/services/identity/internal/app/services/account/operations/update/impl"
	"grovehub/services/identity/internal/app/services/accountrole"
	accountroleimpl "grovehub/services/identity/internal/app/services/accountrole/impl"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/approval/operations/cutover"
	approvalreadimpl "grovehub/services/identity/internal/app/services/approval/operations/read/impl"
	auth "grovehub/services/identity/internal/app/services/authentication"
	authorization "grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/capability"
	credentialimpl "grovehub/services/identity/internal/app/services/credential/impl"
	invitation "grovehub/services/identity/internal/app/services/registration/operations/invitation"
	resendimpl "grovehub/services/identity/internal/app/services/registration/operations/resend/impl"
	registry "grovehub/services/identity/internal/app/services/registry"
	registryimpl "grovehub/services/identity/internal/app/services/registry/impl"
	role "grovehub/services/identity/internal/app/services/role"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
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
	catalog           *catalog.Operation
	registry          registry.Service
	roles             role.Service
	auth              auth.Service
	worker            invitation.WorkerRunner
}

func (b *builder) newServices(repositories repositories, cfg config.Config) (serviceGraph, error) {
	credentials := credentialimpl.New(repositories.credentials)
	invitations := invitation.New(repositories.tokens, repositories.mail, cfg)
	accountEvents := b.newEvents()

	reader := repositories.accounts
	accountValidator := validator.New()
	accountMapper := mapper.New()

	reads := accountimpl.New(
		getimpl.New(reader, accountMapper),
		search.New(searchimpl.New(reader, accountMapper, accountValidator)),
	)

	worker := invitation.NewWorker(invitation.WorkerDependencies{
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
	gate := cutover.New(b.tenantState)
	policy := routepolicy.NewWithExecution(authorizer, gate, session.ActiveTenantCheck(b.tenantState))
	readiness := repositories.readiness
	proofs := eligibility.NewProofGuard(reader, repositories.tokens, repositories.authority, readiness, repositories.accountRoles, repositories.authorization)
	approved := invitation.NewApproved(reader, repositories.accountRoles, repositories.authorization, invitations)
	registration := registrationbootstrap.New(registrationbootstrap.Dependencies{
		Writer:     repositories.registration,
		Foundation: b.foundation,
		Validator:  accountValidator,
		Locker:     repositories.authority,
		Readiness:  readiness,
		Authorizer: authorizer,
		Events:     registrationproducer.New(b.audit),
	})
	accounts := accountimpl.NewService(accountimpl.Operations{
		Reader:       reads,
		Policy:       policy,
		Gate:         gate,
		Registration: registration,
		Resend:       resendimpl.NewNormalized(repositories.authority, readiness, authorizer, repositories.accountRoles, approved, repositories.cooldown),
		Setup:        setupimpl.NewGuarded(setupimpl.NewNormalized(reader, repositories.setup, repositories.tokens, credentials, repositories.authority, readiness, repositories.accountRoles, repositories.authorization, accountEvents), proofs),
		SetupStatus:  setupstatusimpl.New(proofs),
		Update:       updateimpl.NewNormalized(reader, repositories.metadata, repositories.accountRoles, repositories.tokens, repositories.authority, readiness, authorizer, accountMapper, accountValidator, accountmetadataevent.New(b.audit)),
	})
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
	return serviceGraph{
		capabilities:      capabilityimpl.New(repositories.capabilities, repositories.authority, authorizer, gate),
		approvalExecutor:  b.newApprovalExecutor(repositories, reader, authorizer, gate, accountMapper, accountEvents, approved),
		accountRoles:      accountroleimpl.New(repositories.accountRoles, authorizer),
		approvalReads:     approvalreadimpl.New(repositories.approvalReads, repositories.approval, repositories.authority, repositories.authorization),
		approvalMutations: approvalMutations,
		account:           accounts, auth: authentication, worker: worker,
		policy: policy, catalog: catalog.New(repositories.catalog, policy),
		authorization: authorizer, registry: registryimpl.New(repositories.registry),
		roles: rolebootstrap.New(rolebootstrap.Dependencies{
			Repository: repositories.roles,
			Authorizer: authorizer,
			Locker:     repositories.authority,
			Inspector:  repositories.draftInspector,
			Recorder:   metadataproducer.New(b.audit),
		}),
	}, nil
}
