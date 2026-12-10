package impl

import (
	"context"
	"errors"
	"time"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/changepassword"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Guarded struct {
	base     changepassword.Operation
	accounts accountrepo.Reader
	sessions sessionrepo.Repository
	locker   authority.Locker
	tokens   tokenrepo.Repository
	audit    authenticationevents.Recorder
}

var _ changepassword.Operation = (*Guarded)(nil)

func NewGuarded(base changepassword.Operation, accounts accountrepo.Reader, sessions sessionrepo.Repository, locker authority.Locker, tokens tokenrepo.Repository, audit authenticationevents.Recorder) changepassword.Operation {
	return &Guarded{base: base, accounts: accounts, sessions: sessions, locker: locker, tokens: tokens, audit: audit}
}

func (operation *Guarded) Execute(ctx context.Context, password string) error {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.base) || utils.IsNull(operation.accounts) || utils.IsNull(operation.sessions) || utils.IsNull(operation.locker) || utils.IsNull(operation.tokens) {
		return principal.ErrAuthenticationRequired
	}

	actor, err := principal.Require(ctx)
	if err != nil {
		return err
	}
	if actor.TenantID == "" {
		return operation.base.Execute(ctx, password)
	}
	if err := principal.Recent(ctx, authconstants.RecentAuthenticationWindow); err != nil {
		return err
	}
	return operation.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		account, err := operation.accounts.FindByID(tx, actor.AccountID)
		if err != nil || !secrets.IsEligibleRecoveryAccount(account, actor.TenantID) {
			return principal.ErrAuthenticationRequired
		}
		now := time.Now().UTC()
		session, err := operation.sessions.LockActive(tx, actor.AccountID, actor.SessionID, now)
		if errors.Is(err, sessionrepo.ErrInvalidSession) {
			return principal.ErrAuthenticationRequired
		}
		if err != nil {
			return err
		}
		if platformsession.CheckTenantSession(tx, actor.TenantID, session.SessionGeneration) != nil {
			return principal.ErrAuthenticationRequired
		}
		if session.ReauthenticatedAt == nil || session.ReauthenticatedAt.After(now) || now.Sub(*session.ReauthenticatedAt) > authconstants.RecentAuthenticationWindow {
			return principal.ErrRecentAuthenticationRequired
		}
		if err := operation.base.Execute(tx, password); err != nil {
			return err
		}
		if err := secrets.InvalidateRecovery(tx, operation.tokens, actor.AccountID); err != nil {
			return err
		}
		return secrets.RecordActivity(tx, operation.audit, actor.TenantID, actor.AccountID, eventconstants.PasswordChanged)
	})
}
