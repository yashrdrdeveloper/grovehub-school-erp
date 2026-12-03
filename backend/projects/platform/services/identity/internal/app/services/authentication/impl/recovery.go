package impl

import (
	"context"

	dto "grovehub/services/identity/internal/app/dto/authentication"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/authority"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	"grovehub/services/identity/internal/app/services/authentication"
	"grovehub/services/identity/internal/app/services/authentication/operations/changepassword"
	changepasswordimpl "grovehub/services/identity/internal/app/services/authentication/operations/changepassword/impl"
	"grovehub/services/identity/internal/app/services/authentication/operations/exchange"
	exchangeimpl "grovehub/services/identity/internal/app/services/authentication/operations/exchange/impl"
	"grovehub/services/identity/internal/app/services/authentication/operations/forgot"
	forgotimpl "grovehub/services/identity/internal/app/services/authentication/operations/forgot/impl"
	"grovehub/services/identity/internal/app/services/authentication/operations/inspectproof"
	inspectproofimpl "grovehub/services/identity/internal/app/services/authentication/operations/inspectproof/impl"
	"grovehub/services/identity/internal/app/services/authentication/operations/logout"
	logoutimpl "grovehub/services/identity/internal/app/services/authentication/operations/logout/impl"
	"grovehub/services/identity/internal/app/services/authentication/operations/logoutall"
	logoutallimpl "grovehub/services/identity/internal/app/services/authentication/operations/logoutall/impl"
	"grovehub/services/identity/internal/app/services/authentication/operations/reauthenticate"
	reauthenticateimpl "grovehub/services/identity/internal/app/services/authentication/operations/reauthenticate/impl"
	"grovehub/services/identity/internal/app/services/authentication/operations/recoveryproof"
	"grovehub/services/identity/internal/app/services/authentication/operations/resetpassword"
	resetpasswordimpl "grovehub/services/identity/internal/app/services/authentication/operations/resetpassword/impl"
	"grovehub/services/identity/internal/app/services/authentication/operations/revokesession"
	revokesessionimpl "grovehub/services/identity/internal/app/services/authentication/operations/revokesession/impl"
	"grovehub/services/identity/internal/app/services/authentication/strategies"
	normal "grovehub/services/identity/internal/app/services/authentication/strategies/normal"
	loginimpl "grovehub/services/identity/internal/app/services/authentication/strategies/normal/operations/login/impl"
	"grovehub/services/identity/internal/app/services/registration"
)

// RecoveryGuard composes guarded authentication operations while preserving the onboarding delegate.
type RecoveryGuard struct {
	delegate
	forgot         forgot.Operation
	exchange       exchange.Operation
	inspectproof   inspectproof.Operation
	resetpassword  resetpassword.Operation
	changepassword changepassword.Operation
	login          strategies.LoginStrategy
	logout         logout.Operation
	logoutall      logoutall.Operation
	reauthenticate reauthenticate.Operation
	revokesession  revokesession.Operation
}

var _ authentication.Service = (*RecoveryGuard)(nil)

func NewRecoveryGuard(base authentication.Service, accounts accountrepo.Repository, tokens tokenrepo.Repository, sessions sessionrepo.Repository, locker authority.Locker, invitations registration.InvitationSender, audit authenticationevents.Recorder, proofs recoveryproof.Runner) authentication.Service {
	return &RecoveryGuard{
		delegate:       base,
		forgot:         forgotimpl.NewGuarded(accounts, locker, invitations),
		exchange:       exchangeimpl.NewGuarded(base.Exchange, proofs),
		inspectproof:   inspectproofimpl.NewGuarded(base.InspectProof, proofs, tokens),
		resetpassword:  resetpasswordimpl.NewGuarded(base.ResetPassword, proofs, tokens, audit),
		changepassword: changepasswordimpl.NewGuarded(base.ChangePassword, accounts, sessions, locker, tokens, audit),
		login:          normal.New(loginimpl.NewGuarded(base.Login, accounts, locker, audit)),
		logout:         logoutimpl.NewGuarded(base.Logout, locker, audit),
		logoutall:      logoutallimpl.NewGuarded(base.LogoutAll, locker, audit),
		reauthenticate: reauthenticateimpl.NewGuarded(base.Reauthenticate, accounts, locker, audit),
		revokesession:  revokesessionimpl.NewGuarded(base.RevokeSession, locker, audit),
	}
}

func (service *RecoveryGuard) Forgot(ctx context.Context, email string) error {
	return service.forgot.Execute(ctx, email)
}

func (service *RecoveryGuard) Exchange(ctx context.Context, secret string, purpose string) (authentication.Grant, error) {
	return service.exchange.Execute(ctx, secret, purpose)
}

func (service *RecoveryGuard) InspectProof(ctx context.Context, secret string, purpose string) (dto.GrantResult, error) {
	return service.inspectproof.Execute(ctx, secret, purpose)
}

func (service *RecoveryGuard) ResetPassword(ctx context.Context, secret string, password string) error {
	return service.resetpassword.Execute(ctx, secret, password)
}

func (service *RecoveryGuard) ChangePassword(ctx context.Context, password string) error {
	return service.changepassword.Execute(ctx, password)
}

func (service *RecoveryGuard) Login(ctx context.Context, input dto.Login, userAgent string) (authentication.SessionResult, error) {
	return service.login.Login(ctx, input, userAgent)
}

func (service *RecoveryGuard) Logout(ctx context.Context) error {
	return service.logout.Execute(ctx)
}

func (service *RecoveryGuard) LogoutAll(ctx context.Context) (int64, error) {
	return service.logoutall.Execute(ctx)
}

func (service *RecoveryGuard) Reauthenticate(ctx context.Context, password string) error {
	return service.reauthenticate.Execute(ctx, password)
}

func (service *RecoveryGuard) RevokeSession(ctx context.Context, sessionID string) error {
	return service.revokesession.Execute(ctx, sessionID)
}
