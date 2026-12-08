package impl

import (
	"context"
	"time"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/recoveryproof"
	"grovehub/services/identity/internal/app/services/authentication/operations/resetpassword"
)

type Guarded struct {
	base   resetpassword.Operation
	proofs recoveryproof.Runner
	tokens tokenrepo.Repository
	audit  authenticationevents.Recorder
}

var _ resetpassword.Operation = (*Guarded)(nil)

func NewGuarded(base resetpassword.Operation, proofs recoveryproof.Runner, tokens tokenrepo.Repository, audit authenticationevents.Recorder) resetpassword.Operation {
	return &Guarded{base: base, proofs: proofs, tokens: tokens, audit: audit}
}

func (operation *Guarded) Execute(ctx context.Context, secret string, password string) error {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.base) || utils.IsNull(operation.proofs) || utils.IsNull(operation.tokens) {
		return tokenrepo.ErrInvalidToken
	}
	if utils.IsNull(operation.audit) {
		return authenticationevents.ErrUnavailable
	}

	// Validate tenant and version before consuming an attempt. The actual reset
	// rechecks them under the same authority protocol after reservation.
	if err := operation.proofs.Run(ctx, secret, authconstants.ResetGrant, func(tx context.Context, _ entity.Account) error { return nil }); err != nil {
		return err
	}
	hash, err := secrets.Digest(secret, authconstants.ProofSecretBytes)
	if err != nil {
		return tokenrepo.ErrInvalidToken
	}
	if err := operation.tokens.ReserveResetAttempt(ctx, hash, time.Now().UTC()); err != nil {
		return err
	}
	return operation.proofs.Run(ctx, secret, authconstants.ResetGrant, func(tx context.Context, account entity.Account) error {
		if err := operation.base.Execute(tx, secret, password); err != nil {
			return err
		}
		if err := secrets.InvalidateRecovery(tx, operation.tokens, account.AccountID); err != nil {
			return err
		}
		return secrets.RecordActivity(tx, operation.audit, *account.TenantID, account.AccountID, eventconstants.PasswordReset)
	})
}
