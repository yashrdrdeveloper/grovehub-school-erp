package impl

import (
	"context"
	"time"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/entity"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/services/account/operations/setup/eligibility"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/inspectproof"
	"grovehub/services/identity/internal/app/services/authentication/operations/recoveryproof"
)

type Guarded struct {
	base   inspectproof.Operation
	proofs recoveryproof.Runner
	setup  eligibility.ProofRunner
	tokens tokenrepo.Repository
}

var _ inspectproof.Operation = (*Guarded)(nil)

func NewGuarded(base inspectproof.Operation, proofs recoveryproof.Runner, setup eligibility.ProofRunner, tokens tokenrepo.Repository) inspectproof.Operation {
	return &Guarded{base: base, proofs: proofs, setup: setup, tokens: tokens}
}

func (operation *Guarded) Execute(ctx context.Context, secret string, purpose string) (dto.GrantResult, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.base) {
		return dto.GrantResult{}, tokenrepo.ErrInvalidToken
	}

	if utils.IsEqual(purpose, authconstants.InvitationPurpose) {
		if utils.IsNull(operation.setup) {
			return dto.GrantResult{}, tokenrepo.ErrInvalidToken
		}
		var result dto.GrantResult
		err := operation.setup.Run(ctx, secret, authconstants.AccountSetup, func(tx context.Context, _ entity.PasswordToken) error {
			var err error
			result, err = operation.base.Execute(tx, secret, purpose)
			return err
		})
		return result, err
	}

	if utils.IsNotEqual(purpose, authconstants.RecoveryPurpose) && utils.IsNotEqual(purpose, authconstants.ResetGrantPurpose) {
		return operation.base.Execute(ctx, secret, purpose)
	}
	if utils.IsNull(operation.proofs) || utils.IsNull(operation.tokens) {
		return dto.GrantResult{}, tokenrepo.ErrInvalidToken
	}

	tokenPurpose := authconstants.PasswordReset
	if utils.IsEqual(purpose, authconstants.ResetGrantPurpose) {
		tokenPurpose = authconstants.ResetGrant
	}
	var result dto.GrantResult
	err := operation.proofs.Run(ctx, secret, tokenPurpose, func(tx context.Context, _ entity.Account) error {
		var err error
		if utils.IsEqual(tokenPurpose, authconstants.ResetGrant) {
			hash, err := secrets.Digest(secret, authconstants.ProofSecretBytes)
			if err != nil {
				return tokenrepo.ErrInvalidToken
			}
			proof, err := operation.tokens.Inspect(tx, hash, tokenPurpose, time.Now().UTC())
			if err != nil {
				return err
			}
			if proof.Attempts >= authconstants.MaxProofAttempts {
				return tokenrepo.ErrResetAttemptsExceeded
			}
		}
		result, err = operation.base.Execute(tx, secret, purpose)
		return err
	})
	if err != nil {
		return dto.GrantResult{}, err
	}
	return result, nil
}
