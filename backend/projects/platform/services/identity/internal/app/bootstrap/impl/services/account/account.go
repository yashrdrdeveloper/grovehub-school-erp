package account

import (
	"grovehub/libs/core/utils"
	foundation "grovehub/services/foundation/client/person"
	registrationbootstrap "grovehub/services/identity/internal/app/bootstrap/impl/services/registration"
	accountproducer "grovehub/services/identity/internal/app/events/producers/account"
	"grovehub/services/identity/internal/app/events/producers/accountmetadata"
	registrationproducer "grovehub/services/identity/internal/app/events/producers/registration"
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	repo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountmembership"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/repository/invitation"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/repository/registrationreceipt"
	"grovehub/services/identity/internal/app/services/account"
	accountimpl "grovehub/services/identity/internal/app/services/account/impl"
	accountcreateimpl "grovehub/services/identity/internal/app/services/account/operations/create/impl"
	getimpl "grovehub/services/identity/internal/app/services/account/operations/get/impl"
	accountresendimpl "grovehub/services/identity/internal/app/services/account/operations/resend/impl"
	searchoperationimpl "grovehub/services/identity/internal/app/services/account/operations/search/impl"
	searchimpl "grovehub/services/identity/internal/app/services/account/operations/search/strategies/impl"
	"grovehub/services/identity/internal/app/services/account/operations/setup/eligibility"
	setupimpl "grovehub/services/identity/internal/app/services/account/operations/setup/impl"
	setupstatusimpl "grovehub/services/identity/internal/app/services/account/operations/setupstatus/impl"
	updateimpl "grovehub/services/identity/internal/app/services/account/operations/update/impl"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	"grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/registration/operations/resend"
	resendimpl "grovehub/services/identity/internal/app/services/registration/operations/resend/impl"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
	validator "grovehub/services/identity/internal/app/validators/account"
)

type Dependencies struct {
	Accounts             repo.Reader
	RegistrationAccounts repo.Repository
	Memberships          accountmembership.Repository
	RegistrationReceipts registrationreceipt.Repository
	Setup                repo.SetupWriter
	Metadata             repo.MetadataWriter
	Assignments          accountrole.Repository
	Snapshots            authrepo.Repository
	Tokens               tokenrepo.Repository
	Locker               authority.Locker
	Readiness            approvalpolicy.Readiness
	Cooldown             invitation.CooldownReader
	Foundation           foundation.Client
	Credentials          credential.Service
	Authorizer           authorization.Service
	Policy               routepolicy.Authorizer
	Gate                 routepolicy.ExecutionGate
	Invitations          resend.ApprovedSender
	Proofs               eligibility.ProofRunner
	Mapper               accountmapper.Mapper
	Validator            validator.Validator
	Events               accountproducer.ChangedProducer
	RegistrationEvents   registrationproducer.Producer
	MetadataEvents       accountmetadata.Recorder
}

func New(input Dependencies) (account.Service, error) {
	if utils.IsNull(input.Accounts) || utils.IsNull(input.RegistrationAccounts) || utils.IsNull(input.RegistrationReceipts) || utils.IsNull(input.Setup) ||
		utils.IsNull(input.Metadata) || utils.IsNull(input.Assignments) || utils.IsNull(input.Snapshots) ||
		utils.IsNull(input.Tokens) || utils.IsNull(input.Locker) || utils.IsNull(input.Readiness) ||
		utils.IsNull(input.Cooldown) || utils.IsNull(input.Foundation) || utils.IsNull(input.Credentials) ||
		utils.IsNull(input.Authorizer) || utils.IsNull(input.Policy) || utils.IsNull(input.Gate) ||
		utils.IsNull(input.Invitations) || utils.IsNull(input.Proofs) || utils.IsNull(input.Mapper) ||
		utils.IsNull(input.Validator) || utils.IsNull(input.Events) || utils.IsNull(input.RegistrationEvents) ||
		utils.IsNull(input.MetadataEvents) {
		return nil, authorization.ErrUnavailable
	}

	reads := accountimpl.New(
		getimpl.New(input.Accounts, input.Mapper, input.Policy, input.Validator),
		searchoperationimpl.New(searchimpl.New(input.Accounts, input.Mapper, input.Validator), input.Policy),
	)
	registration := registrationbootstrap.New(registrationbootstrap.Dependencies{
		Accounts:    input.RegistrationAccounts,
		Memberships: input.Memberships,
		Receipts:    input.RegistrationReceipts,
		Foundation:  input.Foundation,
		Validator:   input.Validator,
		Locker:      input.Locker,
		Readiness:   input.Readiness,
		Authorizer:  input.Authorizer,
		Events:      input.RegistrationEvents,
	})
	return accountimpl.NewService(accountimpl.Operations{
		Reader:      reads,
		Create:      accountcreateimpl.New(input.Policy, input.Gate, registration),
		Resend:      accountresendimpl.New(input.Policy, input.Gate, resendimpl.NewNormalized(input.Locker, input.Readiness, input.Authorizer, input.Assignments, input.Invitations, input.Cooldown)),
		Setup:       setupimpl.NewGuarded(setupimpl.NewNormalized(input.Accounts, input.Setup, input.Tokens, input.Credentials, input.Locker, input.Readiness, input.Assignments, input.Snapshots, input.Events), input.Proofs),
		SetupStatus: setupstatusimpl.New(input.Proofs),
		Update:      updateimpl.NewNormalized(input.Accounts, input.Metadata, input.Assignments, input.Tokens, input.Locker, input.Readiness, input.Authorizer, input.Mapper, input.Validator, input.MetadataEvents, input.Policy, input.Gate),
	}), nil
}
