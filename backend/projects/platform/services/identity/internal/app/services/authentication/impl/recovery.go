package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/authority"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	"grovehub/services/identity/internal/app/services/authentication"
	"grovehub/services/identity/internal/app/services/authentication/operations/recoveryproof"
	"grovehub/services/identity/internal/app/services/registration"
)

// RecoveryGuard serializes strict tenant credential operations with invitation
// delivery and normalized account authority changes. Scope is derived from
// stored accounts/proofs, never a tenant supplied by an anonymous request.
type RecoveryGuard struct {
	delegate
	accounts    accountrepo.Repository
	tokens      tokenrepo.Repository
	sessions    sessionrepo.Repository
	locker      authority.Locker
	invitations registration.InvitationSender
	audit       authenticationevents.Recorder
	proofs      recoveryproof.Runner
}

var _ authentication.Service = (*RecoveryGuard)(nil)

func NewRecoveryGuard(base authentication.Service, accounts accountrepo.Repository, tokens tokenrepo.Repository, sessions sessionrepo.Repository, locker authority.Locker, invitations registration.InvitationSender, audit authenticationevents.Recorder, proofs recoveryproof.Runner) authentication.Service {
	return &RecoveryGuard{delegate: base, accounts: accounts, tokens: tokens, sessions: sessions, locker: locker, invitations: invitations, audit: audit, proofs: proofs}
}

func (service *RecoveryGuard) runProof(ctx context.Context, secret string, purpose entity.TokenPurpose, operation func(context.Context, entity.Account) error) error {
	if utils.IsNull(service.proofs) {
		return tokenrepo.ErrInvalidToken
	}
	return service.proofs.Run(ctx, secret, purpose, operation)
}
