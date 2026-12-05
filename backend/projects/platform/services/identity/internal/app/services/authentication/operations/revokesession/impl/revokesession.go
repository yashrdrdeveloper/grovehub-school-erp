package impl

import (
	"context"

	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	auth "grovehub/services/identity/internal/app/services/authentication"
	revokesession "grovehub/services/identity/internal/app/services/authentication/operations/revokesession"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Service struct {
	sessions sessionrepo.Repository
}

var _ revokesession.Operation = (*Service)(nil)

func New(sessions sessionrepo.Repository) revokesession.Operation {
	return &Service{sessions: sessions}
}

func (op *Service) Execute(ctx context.Context, sessionID string) error {
	if utils.IsNull(ctx) || utils.IsNull(op) || utils.IsNull(op.sessions) {
		return principal.ErrAuthenticationRequired
	}

	actor, err := principal.Require(ctx)
	if err != nil {
		return err
	}
	if _, err := uuid.Parse(sessionID); err != nil {
		return auth.ErrInvalidSessionID
	}
	return op.sessions.Revoke(ctx, actor.AccountID, sessionID)
}
