package impl

import (
	"context"
	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/forgot"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/registration"
	authvalidator "grovehub/services/identity/internal/app/validators/authentication"
)

type Service struct {
	accounts    accountrepo.Repository
	locker      authority.Locker
	invitations registration.InvitationSender
	validator   authvalidator.Validator
}

var _ forgot.Operation = (*Service)(nil)

func New(accounts accountrepo.Repository, locker authority.Locker, invitations registration.InvitationSender, validator authvalidator.Validator) forgot.Operation {
	return &Service{accounts: accounts, locker: locker, invitations: invitations, validator: validator}
}

func (operation *Service) Execute(ctx context.Context, email string) error {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.accounts) || utils.IsNull(operation.locker) || utils.IsNull(operation.invitations) || utils.IsNull(operation.validator) {
		return nil
	}

	input, err := coreannotation.Process(authdto.ForgotPassword{Email: email}, operation.validator.ForgotRules())
	if err != nil {
		return nil
	}
	email = input.Email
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
