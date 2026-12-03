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
	"grovehub/services/identity/internal/app/services/authentication/operations/recoveryproof"
	"grovehub/services/identity/internal/app/services/authentication/operations/resetpassword"
	resetpasswordimpl "grovehub/services/identity/internal/app/services/authentication/operations/resetpassword/impl"
	"grovehub/services/identity/internal/app/services/registration"
)

// RecoveryGuard composes guarded authentication operations while preserving the onboarding delegate.
type RecoveryGuard struct {
	delegate
	accounts       accountrepo.Repository
	locker         authority.Locker
	audit          authenticationevents.Recorder
	forgot         forgot.Operation
	exchange       exchange.Operation
	inspectproof   inspectproof.Operation
	resetpassword  resetpassword.Operation
	changepassword changepassword.Operation
}

var _ authentication.Service = (*RecoveryGuard)(nil)

func NewRecoveryGuard(base authentication.Service, accounts accountrepo.Repository, tokens tokenrepo.Repository, sessions sessionrepo.Repository, locker authority.Locker, invitations registration.InvitationSender, audit authenticationevents.Recorder, proofs recoveryproof.Runner) authentication.Service {
	return &RecoveryGuard{
		delegate:       base,
		accounts:       accounts,
		locker:         locker,
		audit:          audit,
		forgot:         forgotimpl.NewGuarded(accounts, locker, invitations),
		exchange:       exchangeimpl.NewGuarded(base.Exchange, proofs),
		inspectproof:   inspectproofimpl.NewGuarded(base.InspectProof, proofs, tokens),
		resetpassword:  resetpasswordimpl.NewGuarded(base.ResetPassword, proofs, tokens, audit),
		changepassword: changepasswordimpl.NewGuarded(base.ChangePassword, accounts, sessions, locker, tokens, audit),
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
