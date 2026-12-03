package impl

import (
	"context"
	"errors"
	"time"

	coredatabase "grovehub/libs/core/database"
	platformsession "grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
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
	digest, err := secrets.Digest(grant, authconstants.ProofSecretBytes)
	if err != nil {
		return errors.New("invalid reset grant")
	}

	return op.unit.Run(ctx, func(transactionCtx context.Context) error {
		proof, err := op.tokens.Inspect(transactionCtx, digest, entity.ResetGrant, time.Now().UTC())
		if err != nil {
			return err
		}
		account, err := op.accounts.FindByID(transactionCtx, proof.AccountID)
		if err != nil {
			return err
		}
		if account.Status != entity.Active {
			return errors.New("invalid account status")
		}
		if platformsession.CheckAccountGeneration(transactionCtx, account.TenantID, proof.SessionGeneration) != nil {
			return tokenrepo.ErrInvalidToken
		}
		accountID, err := op.tokens.Consume(transactionCtx, digest, entity.ResetGrant, time.Now().UTC())
		if err != nil {
			return err
		}
		if accountID != proof.AccountID {
			return tokenrepo.ErrInvalidToken
		}
		if err := op.credential.Replace(transactionCtx, accountID, password); err != nil {
			return err
		}
		_, err = op.sessions.RevokeAll(transactionCtx, accountID)
		return err
	})
}
