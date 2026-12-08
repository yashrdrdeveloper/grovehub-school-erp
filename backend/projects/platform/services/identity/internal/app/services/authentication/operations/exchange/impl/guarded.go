package impl

import (
	"context"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	"grovehub/services/identity/internal/app/entity"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/services/account/operations/setup/eligibility"
	"grovehub/services/identity/internal/app/services/authentication"
	"grovehub/services/identity/internal/app/services/authentication/operations/exchange"
	"grovehub/services/identity/internal/app/services/authentication/operations/recoveryproof"
)

type Guarded struct {
	base   exchange.Operation
	proofs recoveryproof.Runner
	setup  eligibility.ProofRunner
}

var _ exchange.Operation = (*Guarded)(nil)

func NewGuarded(base exchange.Operation, proofs recoveryproof.Runner, setup eligibility.ProofRunner) exchange.Operation {
	return &Guarded{base: base, proofs: proofs, setup: setup}
}

func (operation *Guarded) Execute(ctx context.Context, secret string, purpose string) (authentication.Grant, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.base) {
		return authentication.Grant{}, tokenrepo.ErrInvalidToken
	}

	if utils.IsEqual(purpose, authconstants.InvitationPurpose) {
		if utils.IsNull(operation.setup) {
			return authentication.Grant{}, tokenrepo.ErrInvalidToken
		}
		var result authentication.Grant
		err := operation.setup.Run(ctx, secret, authconstants.AccountSetup, func(tx context.Context, _ entity.PasswordToken) error {
			var err error
			result, err = operation.base.Execute(tx, secret, purpose)
			return err
		})
		if err != nil {
			return authentication.Grant{}, err
		}
		return result, nil
	}

	if utils.IsNotEqual(purpose, authconstants.RecoveryPurpose) {
		return operation.base.Execute(ctx, secret, purpose)
	}
	if utils.IsNull(operation.proofs) {
		return authentication.Grant{}, tokenrepo.ErrInvalidToken
	}

	var result authentication.Grant
	err := operation.proofs.Run(ctx, secret, authconstants.PasswordReset, func(tx context.Context, _ entity.Account) error {
		var err error
		result, err = operation.base.Execute(tx, secret, purpose)
		return err
	})
	if err != nil {
		return authentication.Grant{}, err
	}
	return result, nil
}
