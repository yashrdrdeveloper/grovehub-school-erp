package impl

import (
	"context"
	"errors"
	"time"

	platformsession "grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (service *RecoveryGuard) ChangePassword(ctx context.Context, password string) error {
	actor, err := principal.Require(ctx)
	if err != nil {
		return err
	}
	if actor.TenantID == "" {
		return service.delegate.ChangePassword(ctx, password)
	}
	if err := principal.Recent(ctx, authconstants.RecentAuthenticationWindow); err != nil {
		return err
	}
	return service.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		account, err := service.accounts.FindByID(tx, actor.AccountID)
		if err != nil || !secrets.IsEligibleRecoveryAccount(account, actor.TenantID) {
			return principal.ErrAuthenticationRequired
		}
		now := time.Now().UTC()
		session, err := service.sessions.LockActive(tx, actor.AccountID, actor.SessionID, now)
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
		if err := service.delegate.ChangePassword(tx, password); err != nil {
			return err
		}
		if err := service.invalidateRecovery(tx, actor.AccountID); err != nil {
			return err
		}
		return service.record(tx, actor.TenantID, actor.AccountID, eventconstants.PasswordChanged)
	})
}
