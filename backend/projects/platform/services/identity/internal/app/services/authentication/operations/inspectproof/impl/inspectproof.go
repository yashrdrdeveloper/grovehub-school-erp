package impl

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"time"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	auth "grovehub/services/identity/internal/app/services/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/inspectproof"
)

type Inspector struct {
	accounts accountrepo.Reader
	tokens   tokenrepo.Repository
}

var _ inspectproof.Operation = (*Inspector)(nil)

func New(accounts accountrepo.Reader, tokens tokenrepo.Repository) inspectproof.Operation {
	return &Inspector{accounts: accounts, tokens: tokens}
}

func (operation *Inspector) Execute(ctx context.Context, proof string, purpose string) (authdto.GrantResult, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.tokens) || utils.IsNull(operation.accounts) {
		return authdto.GrantResult{}, tokenrepo.ErrInvalidToken
	}
	var tokenPurpose authconstants.TokenPurpose
	var expected domainconstants.AccountStatus
	switch purpose {
	case authconstants.RecoveryPurpose:
		tokenPurpose, expected = authconstants.PasswordReset, domainconstants.Active
	case authconstants.InvitationPurpose:
		tokenPurpose, expected = authconstants.AccountSetup, domainconstants.PendingSetup
	case authconstants.ResetGrantPurpose:
		tokenPurpose, expected = authconstants.ResetGrant, domainconstants.Active
	default:
		return authdto.GrantResult{}, tokenrepo.ErrInvalidToken
	}
	digest, err := secrets.Digest(proof, authconstants.ProofSecretBytes)
	if err != nil {
		return authdto.GrantResult{}, tokenrepo.ErrInvalidToken
	}
	now := time.Now().UTC()
	token, err := operation.tokens.Inspect(ctx, digest, tokenPurpose, now)
	if err != nil {
		return authdto.GrantResult{}, err
	}
	account, err := operation.accounts.FindByID(ctx, token.AccountID)
	if err != nil {
		return authdto.GrantResult{}, auth.ErrExpiredProof
	}
	if utils.IsNotEqual(account.Status, expected) || session.CheckAccountGeneration(ctx, account.TenantID, token.SessionGeneration) != nil {
		return authdto.GrantResult{}, tokenrepo.ErrInvalidToken
	}
	remaining := int(time.Until(token.ExpiresAt).Seconds())
	if remaining < 1 {
		return authdto.GrantResult{}, tokenrepo.ErrInvalidToken
	}
	return authdto.GrantResult{Verified: true, Purpose: string(tokenPurpose), ExpiresIn: remaining}, nil
}
