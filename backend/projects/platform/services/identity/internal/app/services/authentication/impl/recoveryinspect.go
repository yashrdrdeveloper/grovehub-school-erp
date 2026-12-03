package impl

import (
	"context"
	"time"

	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/entity"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
)

func (service *RecoveryGuard) InspectProof(ctx context.Context, secret string, purpose string) (dto.GrantResult, error) {
	if purpose != authconstants.RecoveryPurpose && purpose != authconstants.ResetGrantPurpose {
		return service.delegate.InspectProof(ctx, secret, purpose)
	}
	tokenPurpose := entity.PasswordReset
	if purpose == authconstants.ResetGrantPurpose {
		tokenPurpose = entity.ResetGrant
	}
	var result dto.GrantResult
	err := service.runProof(ctx, secret, tokenPurpose, func(tx context.Context, _ entity.Account) error {
		var err error
		if tokenPurpose == entity.ResetGrant {
			hash, err := secrets.Digest(secret, authconstants.ProofSecretBytes)
			if err != nil {
				return tokenrepo.ErrInvalidToken
			}
			proof, err := service.tokens.Inspect(tx, hash, tokenPurpose, time.Now().UTC())
			if err != nil {
				return err
			}
			if proof.Attempts >= authconstants.MaxProofAttempts {
				return tokenrepo.ErrResetAttemptsExceeded
			}
		}
		result, err = service.delegate.InspectProof(tx, secret, purpose)
		return err
	})
	if err != nil {
		return dto.GrantResult{}, err
	}
	return result, nil
}
