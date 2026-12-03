package impl

import (
	"context"
	"time"

	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
)

func (service *RecoveryGuard) invalidateRecovery(ctx context.Context, accountID string) error {
	if err := service.tokens.Invalidate(ctx, accountID, entity.PasswordReset); err != nil {
		return err
	}
	return service.tokens.Invalidate(ctx, accountID, entity.ResetGrant)
}

func (service *RecoveryGuard) ResetPassword(ctx context.Context, secret string, password string) error {
	// Validate tenant and version before consuming an attempt. The actual reset
	// rechecks them under the same authority protocol after reservation.
	if err := service.runProof(ctx, secret, entity.ResetGrant, func(tx context.Context, _ entity.Account) error { return nil }); err != nil {
		return err
	}
	hash, err := secrets.Digest(secret, authconstants.ProofSecretBytes)
	if err != nil {
		return tokenrepo.ErrInvalidToken
	}
	if err := service.tokens.ReserveResetAttempt(ctx, hash, time.Now().UTC()); err != nil {
		return err
	}
	return service.runProof(ctx, secret, entity.ResetGrant, func(tx context.Context, account entity.Account) error {
		if err := service.delegate.ResetPassword(tx, secret, password); err != nil {
			return err
		}
		if err := service.invalidateRecovery(tx, account.AccountID); err != nil {
			return err
		}
		return service.record(tx, *account.TenantID, account.AccountID, eventconstants.PasswordReset)
	})
}
