package impl

import (
	"context"
	"strings"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/authority"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/forgot"
	"grovehub/services/identity/internal/app/services/registration"
)

type Guarded struct {
	accounts    accountrepo.Repository
	locker      authority.Locker
	invitations registration.InvitationSender
}

var _ forgot.Operation = (*Guarded)(nil)

func NewGuarded(accounts accountrepo.Repository, locker authority.Locker, invitations registration.InvitationSender) forgot.Operation {
	return &Guarded{accounts: accounts, locker: locker, invitations: invitations}
}

func (operation *Guarded) Execute(ctx context.Context, email string) error {
	if utils.IsNull(operation.accounts) || utils.IsNull(operation.locker) || utils.IsNull(operation.invitations) {
		return nil
	}

	email = strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(email, "@") {
		return nil
	}
	account, err := operation.accounts.FindByEmail(ctx, email)
	if err != nil || account.Status != entity.Active || account.TenantID == nil || *account.TenantID == "" || secrets.CheckProjectAccount(ctx, account.TenantID) != nil {
		return nil
	}
	tenant := *account.TenantID
	return operation.locker.Run(ctx, tenant, func(tx context.Context) error {
		current, err := operation.accounts.FindByID(tx, account.AccountID)
		if err != nil || !secrets.IsEligibleRecoveryAccount(current, tenant) || current.Email != email {
			return nil
		}
		if platformsession.CheckTenant(tx, tenant) != nil {
			return nil
		}
		return operation.invitations.Queue(tx, current, entity.PasswordReset, "there")
	})
}
