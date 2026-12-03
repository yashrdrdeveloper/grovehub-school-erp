package impl

import (
	"context"
	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	logoutall "grovehub/services/identity/internal/app/services/authentication/operations/logoutall"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Service struct {
	sessions sessionrepo.Repository
}

var _ logoutall.Operation = (*Service)(nil)

func New(sessions sessionrepo.Repository) logoutall.Operation {
	return &Service{sessions: sessions}
}

func (op *Service) Execute(ctx context.Context) (int64, error) {
	if utils.IsNull(ctx) || utils.IsNull(op) || utils.IsNull(op.sessions) {
		return 0, principal.ErrAuthenticationRequired
	}

	actor, err := principal.Require(ctx)
	if err != nil {
		return 0, err
	}
	if err := principal.Recent(ctx, authconstants.RecentAuthenticationWindow); err != nil {
		return 0, err
	}
	return op.sessions.RevokeAll(ctx, actor.AccountID)
}
