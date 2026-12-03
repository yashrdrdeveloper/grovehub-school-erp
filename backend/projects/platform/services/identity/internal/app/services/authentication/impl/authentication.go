// Package impl composes typed Authentication operations; it owns no use-case SQL.
package impl

import (
	"context"

	accountdto "grovehub/services/identity/internal/app/dto/account"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	auth "grovehub/services/identity/internal/app/services/authentication"
	changepassword "grovehub/services/identity/internal/app/services/authentication/operations/changepassword"
	exchange "grovehub/services/identity/internal/app/services/authentication/operations/exchange"
	forgot "grovehub/services/identity/internal/app/services/authentication/operations/forgot"
	"grovehub/services/identity/internal/app/services/authentication/operations/inspectproof"
	logout "grovehub/services/identity/internal/app/services/authentication/operations/logout"
	logoutall "grovehub/services/identity/internal/app/services/authentication/operations/logoutall"
	me "grovehub/services/identity/internal/app/services/authentication/operations/me"
	reauthenticate "grovehub/services/identity/internal/app/services/authentication/operations/reauthenticate"
	refresh "grovehub/services/identity/internal/app/services/authentication/operations/refresh"
	resetpassword "grovehub/services/identity/internal/app/services/authentication/operations/resetpassword"
	revokesession "grovehub/services/identity/internal/app/services/authentication/operations/revokesession"
	sessions "grovehub/services/identity/internal/app/services/authentication/operations/sessions"
	strategies "grovehub/services/identity/internal/app/services/authentication/strategies"
)

// @Service
type Service struct {
	inspectproof   inspectproof.Operation
	login          strategies.LoginStrategy
	refresh        refresh.Operation
	forgot         forgot.Operation
	exchange       exchange.Operation
	resetpassword  resetpassword.Operation
	reauthenticate reauthenticate.Operation
	changepassword changepassword.Operation
	logout         logout.Operation
	logoutall      logoutall.Operation
	sessions       sessions.Operation
	revokesession  revokesession.Operation
	me             me.Operation
}

var _ auth.Service = (*Service)(nil)

// Operations contains the explicit dependencies supplied by the composition root.
type Operations struct {
	InspectProof   inspectproof.Operation
	Login          strategies.LoginStrategy
	Refresh        refresh.Operation
	Forgot         forgot.Operation
	Exchange       exchange.Operation
	ResetPassword  resetpassword.Operation
	Reauthenticate reauthenticate.Operation
	ChangePassword changepassword.Operation
	Logout         logout.Operation
	LogoutAll      logoutall.Operation
	Sessions       sessions.Operation
	RevokeSession  revokesession.Operation
	Me             me.Operation
}

func New(operations Operations) auth.Service {
	return &Service{
		inspectproof:   operations.InspectProof,
		login:          operations.Login,
		refresh:        operations.Refresh,
		forgot:         operations.Forgot,
		exchange:       operations.Exchange,
		resetpassword:  operations.ResetPassword,
		reauthenticate: operations.Reauthenticate,
		changepassword: operations.ChangePassword,
		logout:         operations.Logout,
		logoutall:      operations.LogoutAll,
		sessions:       operations.Sessions,
		revokesession:  operations.RevokeSession,
		me:             operations.Me,
	}
}

func (service *Service) Login(ctx context.Context, input authdto.Login, userAgent string) (auth.SessionResult, error) {
	return service.login.Login(ctx, input, userAgent)
}

func (service *Service) Refresh(ctx context.Context, token string) (auth.RefreshResult, error) {
	return service.refresh.Execute(ctx, token)
}

func (service *Service) Forgot(ctx context.Context, email string) error {
	return service.forgot.Execute(ctx, email)
}

func (service *Service) Exchange(ctx context.Context, secret string, purpose string) (auth.Grant, error) {
	return service.exchange.Execute(ctx, secret, purpose)
}

func (service *Service) InspectProof(ctx context.Context, proof string, purpose string) (authdto.GrantResult, error) {
	return service.inspectproof.Execute(ctx, proof, purpose)
}

func (service *Service) ResetPassword(ctx context.Context, grant string, password string) error {
	return service.resetpassword.Execute(ctx, grant, password)
}

func (service *Service) Reauthenticate(ctx context.Context, password string) error {
	return service.reauthenticate.Execute(ctx, password)
}

func (service *Service) ChangePassword(ctx context.Context, password string) error {
	return service.changepassword.Execute(ctx, password)
}

func (service *Service) Logout(ctx context.Context) error {
	return service.logout.Execute(ctx)
}

func (service *Service) LogoutAll(ctx context.Context) (int64, error) {
	return service.logoutall.Execute(ctx)
}

func (service *Service) ListSessions(ctx context.Context) (authdto.SessionsResult, error) {
	return service.sessions.Execute(ctx)
}

func (service *Service) RevokeSession(ctx context.Context, sessionID string) error {
	return service.revokesession.Execute(ctx, sessionID)
}

func (service *Service) Me(ctx context.Context) (accountdto.Account, error) {
	return service.me.Execute(ctx)
}
