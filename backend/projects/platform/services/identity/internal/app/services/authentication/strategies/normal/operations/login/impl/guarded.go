package impl

import (
	"context"
	"errors"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"strings"

	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/services/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/strategies/normal/operations/login"
	"grovehub/services/identity/internal/app/services/authorization/authority"
)

type Guarded struct {
	base     login.Operation
	accounts accountrepo.Repository
	locker   authority.Locker
	audit    authenticationevents.Recorder
}

var _ login.Operation = (*Guarded)(nil)

func NewGuarded(base login.Operation, accounts accountrepo.Repository, locker authority.Locker, audit authenticationevents.Recorder) login.Operation {
	return &Guarded{base: base, accounts: accounts, locker: locker, audit: audit}
}

func (operation *Guarded) Execute(ctx context.Context, input dto.Login, userAgent string) (authentication.SessionResult, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.base) || utils.IsNull(operation.accounts) || utils.IsNull(operation.locker) {
		return authentication.SessionResult{}, authentication.ErrInvalidCredentials
	}

	email := strings.ToLower(strings.TrimSpace(input.Identifier))
	account, err := operation.accounts.FindByEmail(ctx, email)
	if err != nil || secrets.CheckProjectAccount(ctx, account.TenantID) != nil {
		return authentication.SessionResult{}, authentication.ErrInvalidCredentials
	}
	if utils.IsNotEqual(account.Status, domainconstants.Active) {
		secrets.RecordRejectedLogin(ctx, operation.accounts, operation.locker, operation.audit, account, email)
		return authentication.SessionResult{}, authentication.ErrInvalidCredentials
	}
	if utils.IsNull(account.TenantID) || utils.IsEmpty(*account.TenantID) {
		return operation.base.Execute(ctx, input, userAgent)
	}
	tenant := *account.TenantID
	var result authentication.SessionResult
	err = operation.locker.Run(ctx, tenant, func(tx context.Context) error {
		current, err := operation.accounts.FindByEmail(tx, email)
		if err != nil || utils.IsNotEqual(current.AccountID, account.AccountID) || !secrets.IsEligibleRecoveryAccount(current, tenant) {
			return authentication.ErrInvalidCredentials
		}
		result, err = operation.base.Execute(tx, input, userAgent)
		if err != nil {
			return err
		}
		return secrets.RecordActivity(tx, operation.audit, tenant, current.AccountID, eventconstants.LoginSucceeded)
	})
	if err != nil {
		if errors.Is(err, authentication.ErrInvalidCredentials) {
			secrets.RecordRejectedLogin(ctx, operation.accounts, operation.locker, operation.audit, account, email)
		}
		return authentication.SessionResult{}, err
	}
	return result, nil
}
