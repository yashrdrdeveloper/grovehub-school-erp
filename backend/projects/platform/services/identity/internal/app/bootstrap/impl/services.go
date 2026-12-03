package impl

import (
	"grovehub/libs/platform/session"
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
	updateimpl "grovehub/services/identity/internal/app/services/account/operations/update/impl"
	"grovehub/services/identity/internal/app/services/accountrole"
	accountroleimpl "grovehub/services/identity/internal/app/services/accountrole/impl"
	"grovehub/services/identity/internal/app/services/approval"
	approvalimpl "grovehub/services/identity/internal/app/services/approval/impl"
	"grovehub/services/identity/internal/app/services/approval/operations/cutover"
	approvalreadimpl "grovehub/services/identity/internal/app/services/approval/operations/read/impl"
	auth "grovehub/services/identity/internal/app/services/authentication"
	authimpl "grovehub/services/identity/internal/app/services/authentication/impl"
	recoveryproofimpl "grovehub/services/identity/internal/app/services/authentication/operations/recoveryproof/impl"
	authorization "grovehub/services/identity/internal/app/services/authorization"
	authorizationimpl "grovehub/services/identity/internal/app/services/authorization/impl"
	"grovehub/services/identity/internal/app/services/capability"
	capabilityimpl "grovehub/services/identity/internal/app/services/capability/impl"
	credentialimpl "grovehub/services/identity/internal/app/services/credential/impl"
	invitation "grovehub/services/identity/internal/app/services/registration/operations/invitation"
	registerimpl "grovehub/services/identity/internal/app/services/registration/operations/register/impl"
	resendimpl "grovehub/services/identity/internal/app/services/registration/operations/resend/impl"
	registry "grovehub/services/identity/internal/app/services/registry"
	registryimpl "grovehub/services/identity/internal/app/services/registry/impl"
	role "grovehub/services/identity/internal/app/services/role"
	roleimpl "grovehub/services/identity/internal/app/services/role/impl"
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
	worker            invitationRunner
}

func (b *builder) newServices(repositories repositories, cfg config.Config) serviceGraph {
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
	authentication := newAuthentication(repositories, credentials, invitations, accountMapper)

	worker := invitation.NewWorker(repositories.mail, reader, repositories.tokens, repositories.authority, repositories.accountRoles, repositories.authorization, b.integration, cfg, b.tenantState)

	authorizer := authorizationimpl.New(repositories.authorization)
	gate := cutover.New(b.tenantState)
	policy := routepolicy.NewWithExecution(authorizer, gate, session.ActiveTenantCheck(b.tenantState))
	readiness := repositories.readiness
	proofs := eligibility.NewProofGuard(reader, repositories.tokens, repositories.authority, readiness, repositories.accountRoles, repositories.authorization)
	approved := invitation.NewApproved(reader, repositories.accountRoles, repositories.authorization, invitations)
	accounts := accountimpl.NewOnboarding(reads, gate,
		registerimpl.New(repositories.registration, b.foundation, accountValidator, repositories.authority, readiness, authorizer, registrationproducer.New(b.audit)),
		resendimpl.NewNormalized(repositories.authority, readiness, authorizer, repositories.accountRoles, approved, repositories.cooldown),
		setupimpl.NewNormalized(reader, repositories.setup, repositories.tokens, credentials, repositories.authority, readiness, repositories.accountRoles, repositories.authorization, accountEvents), proofs,
		updateimpl.NewNormalized(reader, repositories.metadata, repositories.accountRoles, repositories.tokens, repositories.authority, readiness, authorizer, accountMapper, accountValidator, accountmetadataevent.New(b.audit)))
	authentication = authimpl.NewOnboarding(authentication, proofs)
	authentication = authimpl.NewRecoveryGuard(authentication, repositories.accounts, repositories.tokens, repositories.sessions, repositories.authority, invitations, authenticationevent.New(b.audit), recoveryproofimpl.New(repositories.accounts, repositories.tokens, repositories.authority))
	return serviceGraph{
		capabilities:      capabilityimpl.New(repositories.capabilities, repositories.authority, authorizer, gate),
		approvalExecutor:  b.newApprovalExecutor(repositories, reader, authorizer, gate, accountMapper, accountEvents, approved),
		accountRoles:      accountroleimpl.New(repositories.accountRoles, authorizer),
		approvalReads:     approvalreadimpl.New(repositories.approvalReads, repositories.approval, repositories.authority, repositories.authorization),
		approvalMutations: approvalimpl.New(repositories.approval, repositories.authority, authorizer, repositories.authorization, reader, repositories.roles, repositories.accountRoles),
		account:           accountimpl.NewGuarded(accounts, policy), auth: authentication, worker: worker,
		policy: policy, catalog: catalog.New(repositories.catalog, policy),
		authorization: authorizer, registry: registryimpl.New(repositories.registry),
		roles: roleimpl.NewAudited(repositories.roles, authorizer, repositories.authority, repositories.draftInspector, metadataproducer.New(b.audit)),
	}
}
