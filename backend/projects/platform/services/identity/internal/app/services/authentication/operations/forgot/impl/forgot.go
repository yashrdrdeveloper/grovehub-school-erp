package impl

import (
	"context"
	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"strings"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/authority"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/forgot"
	"grovehub/services/identity/internal/app/services/registration"
)

type Service struct {
	accounts    accountrepo.Repository
	locker      authority.Locker
	invitations registration.InvitationSender
}

var _ forgot.Operation = (*Service)(nil)

func New(accounts accountrepo.Repository, locker authority.Locker, invitations registration.InvitationSender) forgot.Operation {
	return &Service{accounts: accounts, locker: locker, invitations: invitations}
}

func (operation *Service) Execute(ctx context.Context, email string) error {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.accounts) || utils.IsNull(operation.locker) || utils.IsNull(operation.invitations) {
		return nil
	}

	email = strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(email, "@") {
		return nil
	}
	account, err := operation.accounts.FindByEmail(ctx, email)
	if err != nil || utils.IsNotEqual(account.Status, domainconstants.Active) || utils.IsNull(account.TenantID) || utils.IsEmpty(*account.TenantID) || secrets.CheckProjectAccount(ctx, account.TenantID) != nil {
		return nil
	}
	tenant := *account.TenantID
	return operation.locker.Run(ctx, tenant, func(tx context.Context) error {
		current, err := operation.accounts.FindByID(tx, account.AccountID)
		if err != nil || !secrets.IsEligibleRecoveryAccount(current, tenant) || utils.IsNotEqual(current.Email, email) {
			return nil
		}
		if platformsession.CheckTenant(tx, tenant) != nil {
			return nil
		}
		return operation.invitations.Queue(tx, current, authenticationconstants.PasswordReset, "there")
	})
}
