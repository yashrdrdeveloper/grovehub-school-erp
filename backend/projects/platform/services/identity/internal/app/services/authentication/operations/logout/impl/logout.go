package impl

import (
	"context"
	"grovehub/libs/core/utils"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	logout "grovehub/services/identity/internal/app/services/authentication/operations/logout"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Service struct {
	sessions sessionrepo.Repository
}

var _ logout.Operation = (*Service)(nil)

func New(sessions sessionrepo.Repository) logout.Operation {
	return &Service{sessions: sessions}
}

func (op *Service) Execute(ctx context.Context) error {
	if utils.IsNull(ctx) || utils.IsNull(op) || utils.IsNull(op.sessions) {
		return principal.ErrAuthenticationRequired
	}

	actor, err := principal.Require(ctx)
	if err != nil {
		return err
	}
	return op.sessions.Revoke(ctx, actor.AccountID, actor.SessionID)
}
