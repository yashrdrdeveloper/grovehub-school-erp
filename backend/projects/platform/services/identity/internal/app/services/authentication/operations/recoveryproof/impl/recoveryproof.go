package impl

import (
	"context"
	"time"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/recoveryproof"
	"grovehub/services/identity/internal/app/services/authorization/authority"
)

type Guard struct {
	accounts accountrepo.Reader
	tokens   tokenrepo.Repository
	locker   authority.Locker
}

var _ recoveryproof.Runner = (*Guard)(nil)

func New(accounts accountrepo.Reader, tokens tokenrepo.Repository, locker authority.Locker) recoveryproof.Runner {
	return &Guard{accounts: accounts, tokens: tokens, locker: locker}
}

func (guard *Guard) Run(ctx context.Context, secret string, purpose authconstants.TokenPurpose, operation func(context.Context, entity.Account) error) error {
	if utils.IsNull(ctx) || ctx.Err() != nil || utils.IsNull(guard) ||
		utils.IsNull(guard.accounts) || utils.IsNull(guard.tokens) ||
		utils.IsNull(guard.locker) || utils.IsNull(operation) {
		return tokenrepo.ErrInvalidToken
	}
	if utils.IsNotEqual(purpose, authconstants.PasswordReset) && utils.IsNotEqual(purpose, authconstants.ResetGrant) {
		return tokenrepo.ErrInvalidToken
	}

	hash, err := secrets.Digest(secret, authconstants.ProofSecretBytes)
	if err != nil {
		return tokenrepo.ErrInvalidToken
	}
	proof, err := guard.tokens.Inspect(ctx, hash, purpose, time.Now().UTC())
	if err != nil {
		return tokenrepo.ErrInvalidToken
	}
	account, err := guard.accounts.FindByID(ctx, proof.AccountID)
	if err != nil || account.TenantID == nil || *account.TenantID == "" || secrets.CheckProjectAccount(ctx, account.TenantID) != nil {
		return tokenrepo.ErrInvalidToken
	}
	tenant := *account.TenantID
	return guard.locker.Run(ctx, tenant, func(tx context.Context) error {
		currentProof, err := guard.tokens.Inspect(tx, hash, purpose, time.Now().UTC())
		if err != nil || currentProof.AccountID != account.AccountID || currentProof.AccountVersion == nil {
			return tokenrepo.ErrInvalidToken
		}
		current, err := guard.accounts.FindByID(tx, currentProof.AccountID)
		if err != nil || !secrets.IsEligibleRecoveryAccount(current, tenant) || current.Version != *currentProof.AccountVersion {
			return tokenrepo.ErrInvalidToken
		}
		if platformsession.CheckTenantSession(tx, tenant, currentProof.SessionGeneration) != nil {
			return tokenrepo.ErrInvalidToken
		}
		return operation(tx, current)
	})
}
