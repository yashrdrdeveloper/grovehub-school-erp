package impl

import (
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	auth "grovehub/services/identity/internal/app/services/authentication"
	authimpl "grovehub/services/identity/internal/app/services/authentication/impl"
	changepasswordimpl "grovehub/services/identity/internal/app/services/authentication/operations/changepassword/impl"
	exchangeimpl "grovehub/services/identity/internal/app/services/authentication/operations/exchange/impl"
	forgotimpl "grovehub/services/identity/internal/app/services/authentication/operations/forgot/impl"
	inspectimpl "grovehub/services/identity/internal/app/services/authentication/operations/inspectproof/impl"
	logoutimpl "grovehub/services/identity/internal/app/services/authentication/operations/logout/impl"
	logoutallimpl "grovehub/services/identity/internal/app/services/authentication/operations/logoutall/impl"
	meimpl "grovehub/services/identity/internal/app/services/authentication/operations/me/impl"
	reauthenticateimpl "grovehub/services/identity/internal/app/services/authentication/operations/reauthenticate/impl"
	refreshimpl "grovehub/services/identity/internal/app/services/authentication/operations/refresh/impl"
	resetpasswordimpl "grovehub/services/identity/internal/app/services/authentication/operations/resetpassword/impl"
	revokesessionimpl "grovehub/services/identity/internal/app/services/authentication/operations/revokesession/impl"
	sessionsimpl "grovehub/services/identity/internal/app/services/authentication/operations/sessions/impl"
	normal "grovehub/services/identity/internal/app/services/authentication/strategies/normal"
	loginimpl "grovehub/services/identity/internal/app/services/authentication/strategies/normal/operations/login/impl"
	"grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/registration"
)

func newAuthentication(repositories repositories, credentials credential.Service, invitations registration.InvitationSender, mapper accountmapper.Mapper) auth.Service {
	return authimpl.New(authimpl.Operations{
		InspectProof:   inspectimpl.New(repositories.accounts, repositories.tokens),
		Login:          normal.New(loginimpl.New(repositories.accounts, repositories.sessions, credentials)),
		Refresh:        refreshimpl.New(repositories.accounts, repositories.sessions),
		Forgot:         forgotimpl.New(repositories.accounts, invitations, repositories.unit),
		Exchange:       exchangeimpl.New(repositories.accounts, repositories.tokens, repositories.unit),
		ResetPassword:  resetpasswordimpl.New(repositories.accounts, repositories.sessions, repositories.tokens, credentials, repositories.unit),
		Reauthenticate: reauthenticateimpl.New(repositories.sessions, credentials),
		ChangePassword: changepasswordimpl.New(repositories.sessions, credentials, repositories.unit),
		Logout:         logoutimpl.New(repositories.sessions),
		LogoutAll:      logoutallimpl.New(repositories.sessions),
		Sessions:       sessionsimpl.New(repositories.sessions),
		RevokeSession:  revokesessionimpl.New(repositories.sessions),
		Me:             meimpl.New(repositories.accounts, mapper),
	})
}
