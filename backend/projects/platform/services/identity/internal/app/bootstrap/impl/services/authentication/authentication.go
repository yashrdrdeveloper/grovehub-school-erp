package authentication

import (
	"errors"

	"grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountmembership"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	"grovehub/services/identity/internal/app/services/account/operations/setup/eligibility"
	auth "grovehub/services/identity/internal/app/services/authentication"
	authimpl "grovehub/services/identity/internal/app/services/authentication/impl"
	changepasswordimpl "grovehub/services/identity/internal/app/services/authentication/operations/changepassword/impl"
	exchangeimpl "grovehub/services/identity/internal/app/services/authentication/operations/exchange/impl"
	forgotimpl "grovehub/services/identity/internal/app/services/authentication/operations/forgot/impl"
	inspectimpl "grovehub/services/identity/internal/app/services/authentication/operations/inspectproof/impl"
	loginimpl "grovehub/services/identity/internal/app/services/authentication/operations/login/impl"
	logoutimpl "grovehub/services/identity/internal/app/services/authentication/operations/logout/impl"
	logoutallimpl "grovehub/services/identity/internal/app/services/authentication/operations/logoutall/impl"
	meimpl "grovehub/services/identity/internal/app/services/authentication/operations/me/impl"
	reauthenticateimpl "grovehub/services/identity/internal/app/services/authentication/operations/reauthenticate/impl"
	recoveryproofimpl "grovehub/services/identity/internal/app/services/authentication/operations/recoveryproof/impl"
	refreshimpl "grovehub/services/identity/internal/app/services/authentication/operations/refresh/impl"
	resetpasswordimpl "grovehub/services/identity/internal/app/services/authentication/operations/resetpassword/impl"
	revokesessionimpl "grovehub/services/identity/internal/app/services/authentication/operations/revokesession/impl"
	sessionsimpl "grovehub/services/identity/internal/app/services/authentication/operations/sessions/impl"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/registration"
	validatorimpl "grovehub/services/identity/internal/app/validators/authentication/impl"
)

var ErrDependenciesRequired = errors.New("authentication dependencies required")

type Dependencies struct {
	Accounts    accountrepo.Repository
	Memberships accountmembership.Repository
	TenantState session.TenantStateLookup
	Tokens      tokenrepo.Repository
	Sessions    sessionrepo.Repository
	Locker      authority.Locker
	Unit        database.UnitOfWork
	Credentials credential.Service
	Invitations registration.InvitationSender
	Mapper      accountmapper.Mapper
	Audit       authenticationevents.Recorder
	SetupProofs eligibility.ProofRunner
}

// New composes a single authentication service with guarded operations.
func New(input Dependencies) (auth.Service, error) {
	if utils.IsNull(input.Accounts) || utils.IsNull(input.Memberships) || input.TenantState == nil || utils.IsNull(input.Tokens) ||
		utils.IsNull(input.Sessions) || utils.IsNull(input.Locker) || utils.IsNull(input.Unit) ||
		utils.IsNull(input.Credentials) || utils.IsNull(input.Invitations) ||
		utils.IsNull(input.Mapper) || utils.IsNull(input.Audit) || utils.IsNull(input.SetupProofs) {
		return nil, ErrDependenciesRequired
	}

	proofs := recoveryproofimpl.New(input.Accounts, input.Tokens, input.Locker)
	inspect := inspectimpl.New(input.Accounts, input.Tokens)
	validator := validatorimpl.New()
	login := loginimpl.New(input.Accounts, input.Memberships, input.TenantState, input.Sessions, input.Credentials, validator)
	exchange := exchangeimpl.New(input.Accounts, input.Tokens, input.Unit)
	reset := resetpasswordimpl.New(input.Accounts, input.Sessions, input.Tokens, input.Credentials, input.Unit)
	reauthenticate := reauthenticateimpl.New(input.Sessions, input.Credentials)
	change := changepasswordimpl.New(input.Sessions, input.Credentials, input.Unit)
	logout := logoutimpl.New(input.Sessions)
	logoutAll := logoutallimpl.New(input.Sessions)
	revoke := revokesessionimpl.New(input.Sessions)

	return authimpl.New(authimpl.Operations{
		InspectProof:   inspectimpl.NewGuarded(inspect, proofs, input.SetupProofs, input.Tokens),
		Login:          loginimpl.NewGuarded(login, input.Accounts, input.Memberships, input.TenantState, input.Locker, input.Audit),
		Refresh:        refreshimpl.New(input.Accounts, input.Sessions),
		Forgot:         forgotimpl.New(input.Accounts, input.Locker, input.Invitations, validator),
		Exchange:       exchangeimpl.NewGuarded(exchange, proofs, input.SetupProofs),
		ResetPassword:  resetpasswordimpl.NewGuarded(reset, proofs, input.Tokens, input.Audit),
		Reauthenticate: reauthenticateimpl.NewGuarded(reauthenticate, input.Accounts, input.Locker, input.Audit),
		ChangePassword: changepasswordimpl.NewGuarded(change, input.Accounts, input.Sessions, input.Locker, input.Tokens, input.Audit),
		Logout:         logoutimpl.NewGuarded(logout, input.Locker, input.Audit),
		LogoutAll:      logoutallimpl.NewGuarded(logoutAll, input.Locker, input.Audit),
		Sessions:       sessionsimpl.New(input.Sessions),
		RevokeSession:  revokesessionimpl.NewGuarded(revoke, input.Locker, input.Audit),
		Me:             meimpl.New(input.Accounts, input.Memberships, input.TenantState, input.Mapper),
	}), nil
}
