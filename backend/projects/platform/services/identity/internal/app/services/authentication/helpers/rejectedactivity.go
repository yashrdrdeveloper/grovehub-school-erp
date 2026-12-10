package helpers

import (
	"context"
	"log/slog"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/security/principal"
)

// Rejected credentials must not create a session or claim the target account
// authenticated. Persist separately, after the failed business transaction
// rolls back; keep the public error identical even when auditing is unavailable.
func RecordRejectedLogin(ctx context.Context, accounts accountrepo.Reader, locker authority.Locker, audit authenticationevents.Recorder, account entity.Account, identifier string) {
	if utils.IsNull(accounts) || utils.IsNull(locker) || account.TenantID == nil || *account.TenantID == "" {
		return
	}
	tenant := *account.TenantID
	bounded, cancel := context.WithTimeout(ctx, authconstants.RejectedAuditTimeout)
	defer cancel()
	err := locker.Run(bounded, tenant, func(tx context.Context) error {
		current, err := accounts.FindByID(tx, account.AccountID)
		if err != nil {
			return err
		}
		if current.TenantID == nil || *current.TenantID != tenant || current.Email != identifier || CheckProjectAccount(tx, current.TenantID) != nil {
			return nil
		}
		if utils.IsNull(audit) {
			return authenticationevents.ErrUnavailable
		}
		return audit.RecordRejectedLogin(tx, tenant, current.AccountID)
	})
	if err != nil {
		slog.WarnContext(ctx, authconstants.AuthenticationFailureAuditUnavailableMessage, authconstants.RejectedAuditOperationLogKey, eventconstants.LoginFailed)
	}
}

func RecordRejectedReauthentication(ctx context.Context, accounts accountrepo.Reader, locker authority.Locker, audit authenticationevents.Recorder) {
	if utils.IsNull(accounts) || utils.IsNull(locker) {
		return
	}

	actor, err := principal.Require(ctx)
	if err != nil || actor.TenantID == "" {
		return
	}
	bounded, cancel := context.WithTimeout(ctx, authconstants.RejectedAuditTimeout)
	defer cancel()
	err = locker.Run(bounded, actor.TenantID, func(tx context.Context) error {
		account, err := accounts.FindByID(tx, actor.AccountID)
		if err != nil {
			return err
		}
		if !IsEligibleRecoveryAccount(account, actor.TenantID) {
			return nil
		}
		return RecordActivity(tx, audit, actor.TenantID, actor.AccountID, eventconstants.ReauthenticationFailed)
	})
	if err != nil {
		slog.WarnContext(ctx, authconstants.AuthenticationFailureAuditUnavailableMessage, authconstants.RejectedAuditOperationLogKey, eventconstants.ReauthenticationFailed)
	}
}
