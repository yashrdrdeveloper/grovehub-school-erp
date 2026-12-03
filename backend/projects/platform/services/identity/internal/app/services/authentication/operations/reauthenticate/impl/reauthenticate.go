package impl

import (
	"context"
	"grovehub/libs/core/utils"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	auth "grovehub/services/identity/internal/app/services/authentication"
	reauthenticate "grovehub/services/identity/internal/app/services/authentication/operations/reauthenticate"
	credential "grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/security/principal"
	"time"
)

type Service struct {
	sessions   sessionrepo.Repository
	credential credential.Service
}

var _ reauthenticate.Operation = (*Service)(nil)

func New(sessions sessionrepo.Repository, credentials credential.Service) reauthenticate.Operation {
	return &Service{sessions: sessions, credential: credentials}
}

func (op *Service) Execute(ctx context.Context, password string) error {
	if utils.IsNull(ctx) || utils.IsNull(op) || utils.IsNull(op.sessions) || utils.IsNull(op.credential) {
		return auth.ErrInvalidCredentials
	}

	actor, err := principal.Require(ctx)
	if err != nil {
		return err
	}
	valid, err := op.credential.Verify(ctx, actor.AccountID, password)
	if err != nil || !valid {
		return auth.ErrInvalidCredentials
	}
	return op.sessions.Reauthenticate(ctx, actor.SessionID, time.Now().UTC())
}
