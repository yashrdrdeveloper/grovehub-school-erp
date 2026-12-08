package impl

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"time"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	auth "grovehub/services/identity/internal/app/services/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	resetpassword "grovehub/services/identity/internal/app/services/authentication/operations/resetpassword"
	credential "grovehub/services/identity/internal/app/services/credential"
)

type Service struct {
	accounts   accountrepo.Repository
	sessions   sessionrepo.Repository
	tokens     tokenrepo.Repository
	credential credential.Service
	unit       coredatabase.UnitOfWork
}

var _ resetpassword.Operation = (*Service)(nil)

func New(accounts accountrepo.Repository, sessions sessionrepo.Repository, tokens tokenrepo.Repository, credentials credential.Service, unit coredatabase.UnitOfWork) resetpassword.Operation {
	return &Service{accounts: accounts, sessions: sessions, tokens: tokens, credential: credentials, unit: unit}
}

func (op *Service) Execute(ctx context.Context, grant string, password string) error {
	if utils.IsNull(ctx) || utils.IsNull(op) || utils.IsNull(op.accounts) || utils.IsNull(op.sessions) || utils.IsNull(op.tokens) || utils.IsNull(op.credential) || utils.IsNull(op.unit) {
		return tokenrepo.ErrInvalidToken
	}

	digest, err := secrets.Digest(grant, authconstants.ProofSecretBytes)
	if err != nil {
		return auth.ErrInvalidResetGrant
	}

	return op.unit.Run(ctx, func(transactionCtx context.Context) error {
		proof, err := op.tokens.Inspect(transactionCtx, digest, authconstants.ResetGrant, time.Now().UTC())
		if err != nil {
			return err
		}
		account, err := op.accounts.FindByID(transactionCtx, proof.AccountID)
		if err != nil {
			return err
		}
		if utils.IsNotEqual(account.Status, domainconstants.Active) {
			return auth.ErrInvalidAccountStatus
		}
		if platformsession.CheckAccountGeneration(transactionCtx, account.TenantID, proof.SessionGeneration) != nil {
			return tokenrepo.ErrInvalidToken
		}
		accountID, err := op.tokens.Consume(transactionCtx, digest, authconstants.ResetGrant, time.Now().UTC())
		if err != nil {
			return err
		}
		if utils.IsNotEqual(accountID, proof.AccountID) {
			return tokenrepo.ErrInvalidToken
		}
		if err := op.credential.Replace(transactionCtx, accountID, password); err != nil {
			return err
		}
		_, err = op.sessions.RevokeAll(transactionCtx, accountID)
		return err
	})
}
