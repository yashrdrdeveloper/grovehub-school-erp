package impl

import (
	"context"
	"errors"
	"log/slog"

	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	"grovehub/services/identity/internal/app/services/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (service *RecoveryGuard) record(ctx context.Context, tenant string, accountID string, operation string) error {
	if service.audit == nil {
		return authenticationevents.ErrUnavailable
	}
	return service.audit.Record(ctx, tenant, accountID, operation)
}

func (service *RecoveryGuard) recordSelf(ctx context.Context, operation string, action func(context.Context) error) error {
	actor, err := principal.Require(ctx)
	if err != nil {
		return err
	}
	if actor.TenantID == "" {
		return action(ctx)
	}
	return service.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		if err := action(tx); err != nil {
			return err
		}
		return service.record(tx, actor.TenantID, actor.AccountID, operation)
	})
}

func (service *RecoveryGuard) Logout(ctx context.Context) error {
	return service.recordSelf(ctx, eventconstants.Logout, service.delegate.Logout)
}

func (service *RecoveryGuard) LogoutAll(ctx context.Context) (int64, error) {
	var count int64
	err := service.recordSelf(ctx, eventconstants.LogoutAll, func(tx context.Context) error {
		var err error
		count, err = service.delegate.LogoutAll(tx)
		return err
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (service *RecoveryGuard) RevokeSession(ctx context.Context, sessionID string) error {
	return service.recordSelf(ctx, eventconstants.SessionRevoked, func(tx context.Context) error { return service.delegate.RevokeSession(tx, sessionID) })
}

func (service *RecoveryGuard) Reauthenticate(ctx context.Context, password string) error {
	err := service.recordSelf(ctx, eventconstants.Reauthenticated, func(tx context.Context) error { return service.delegate.Reauthenticate(tx, password) })
	if errors.Is(err, authentication.ErrInvalidCredentials) {
		service.recordRejectedReauthentication(ctx)
	}
	return err
}

// Rejected credentials must not create a session or claim the target account
// authenticated. Persist separately, after the failed business transaction
// rolls back; keep the public error identical even when auditing is unavailable.
func (service *RecoveryGuard) recordRejectedLogin(ctx context.Context, account entity.Account, identifier string) {
	if account.TenantID == nil || *account.TenantID == "" {
		return
	}
	tenant := *account.TenantID
	bounded, cancel := context.WithTimeout(ctx, authconstants.RejectedAuditTimeout)
	defer cancel()
	err := service.locker.Run(bounded, tenant, func(tx context.Context) error {
		current, err := service.accounts.FindByID(tx, account.AccountID)
		if err != nil {
			return err
		}
		if current.TenantID == nil || *current.TenantID != tenant || current.Email != identifier || secrets.CheckProjectAccount(tx, current.TenantID) != nil {
			return nil
		}
		if service.audit == nil {
			return authenticationevents.ErrUnavailable
		}
		return service.audit.RecordRejectedLogin(tx, tenant, current.AccountID)
	})
	if err != nil {
		slog.WarnContext(ctx, "authentication failure audit unavailable", "operation", eventconstants.LoginFailed)
	}
}

func (service *RecoveryGuard) recordRejectedReauthentication(ctx context.Context) {
	actor, err := principal.Require(ctx)
	if err != nil || actor.TenantID == "" {
		return
	}
	bounded, cancel := context.WithTimeout(ctx, authconstants.RejectedAuditTimeout)
	defer cancel()
	err = service.locker.Run(bounded, actor.TenantID, func(tx context.Context) error {
		account, err := service.accounts.FindByID(tx, actor.AccountID)
		if err != nil {
			return err
		}
		if !secrets.IsEligibleRecoveryAccount(account, actor.TenantID) {
			return nil
		}
		return service.record(tx, actor.TenantID, actor.AccountID, eventconstants.ReauthenticationFailed)
	})
	if err != nil {
		slog.WarnContext(ctx, "authentication failure audit unavailable", "operation", eventconstants.ReauthenticationFailed)
	}
}
