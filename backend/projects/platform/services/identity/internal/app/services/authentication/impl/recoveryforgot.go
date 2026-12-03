package impl

import (
	"context"
	"strings"

	platformsession "grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/entity"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
)

func (service *RecoveryGuard) Forgot(ctx context.Context, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(email, "@") {
		return nil
	}
	account, err := service.accounts.FindByEmail(ctx, email)
	if err != nil || account.Status != entity.Active || account.TenantID == nil || *account.TenantID == "" || secrets.CheckProjectAccount(ctx, account.TenantID) != nil {
		return nil
	}
	tenant := *account.TenantID
	return service.locker.Run(ctx, tenant, func(tx context.Context) error {
		current, err := service.accounts.FindByID(tx, account.AccountID)
		if err != nil || !secrets.IsEligibleRecoveryAccount(current, tenant) || current.Email != email {
			return nil
		}
		if platformsession.CheckTenant(tx, tenant) != nil {
			return nil
		}
		return service.invitations.Queue(tx, current, entity.PasswordReset, "there")
	})
}
