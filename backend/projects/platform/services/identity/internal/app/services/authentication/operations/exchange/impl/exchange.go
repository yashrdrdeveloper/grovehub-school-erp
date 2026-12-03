package impl

import (
	"context"
	"errors"
	"grovehub/libs/core/utils"
	"time"

	coredatabase "grovehub/libs/core/database"
	platformsession "grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	auth "grovehub/services/identity/internal/app/services/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	exchange "grovehub/services/identity/internal/app/services/authentication/operations/exchange"
)

type Service struct {
	accounts accountrepo.Repository
	tokens   tokenrepo.Repository
	unit     coredatabase.UnitOfWork
}

var _ exchange.Operation = (*Service)(nil)

func New(accounts accountrepo.Repository, tokens tokenrepo.Repository, unit coredatabase.UnitOfWork) exchange.Operation {
	return &Service{accounts: accounts, tokens: tokens, unit: unit}
}

func (op *Service) Execute(ctx context.Context, secret string, purpose string) (auth.Grant, error) {
	if utils.IsNull(ctx) || utils.IsNull(op) || utils.IsNull(op.accounts) || utils.IsNull(op.tokens) || utils.IsNull(op.unit) {
		return auth.Grant{}, tokenrepo.ErrInvalidToken
	}

	var tokenPurpose entity.TokenPurpose
	var grantPurpose entity.TokenPurpose
	switch purpose {
	case authconstants.RecoveryPurpose:
		tokenPurpose = entity.PasswordReset
		grantPurpose = entity.ResetGrant
	case authconstants.InvitationPurpose:
		tokenPurpose = entity.AccountSetup
		grantPurpose = entity.SetupGrant
	default:
		return auth.Grant{}, errors.New("invalid proof purpose")
	}

	digest, err := secrets.Digest(secret, authconstants.ProofSecretBytes)
	if err != nil {
		return auth.Grant{}, errors.New("invalid proof")
	}
	grantSecret, err := secrets.NewSecret(authconstants.ProofSecretBytes)
	if err != nil {
		return auth.Grant{}, err
	}
	grantDigest, err := secrets.Digest(grantSecret, authconstants.ProofSecretBytes)
	if err != nil {
		return auth.Grant{}, err
	}

	err = op.unit.Run(ctx, func(transactionCtx context.Context) error {
		proof, err := op.tokens.Inspect(transactionCtx, digest, tokenPurpose, time.Now().UTC())
		if err != nil {
			return err
		}
		account, err := op.accounts.FindByID(transactionCtx, proof.AccountID)
		if err != nil {
			return err
		}
		if utils.IsEqual(tokenPurpose, entity.AccountSetup) && (utils.IsNotEqual(account.Status, entity.PendingSetup) || (utils.IsNotNull(proof.AccountVersion) && utils.IsNotEqual(*proof.AccountVersion, account.Version))) {
			return errors.New("account setup no longer available")
		}
		if utils.IsEqual(tokenPurpose, entity.PasswordReset) && utils.IsNotEqual(account.Status, entity.Active) {
			return errors.New("password reset no longer available")
		}

		if platformsession.CheckAccountGeneration(transactionCtx, account.TenantID, proof.SessionGeneration) != nil {
			return tokenrepo.ErrInvalidToken
		}
		accountID, err := op.tokens.Consume(transactionCtx, digest, tokenPurpose, time.Now().UTC())
		if err != nil {
			return err
		}
		if utils.IsNotEqual(accountID, proof.AccountID) {
			return tokenrepo.ErrInvalidToken
		}
		now := time.Now().UTC()
		return op.tokens.Issue(transactionCtx, entity.PasswordToken{
			TokenHash:         grantDigest,
			AccountID:         accountID,
			Purpose:           grantPurpose,
			AccountVersion:    proof.AccountVersion,
			SessionGeneration: proof.SessionGeneration,
			ExpiresAt:         now.Add(authconstants.GrantLifetime),
			CreatedAt:         now,
		})
	})
	if err != nil {
		return auth.Grant{}, errors.New("invalid or expired proof")
	}

	return auth.Grant{
		Secret: grantSecret,
		Data: authdto.GrantResult{
			Verified:  true,
			Purpose:   string(tokenPurpose),
			ExpiresIn: authconstants.GrantMaxAge,
		},
	}, nil
}
