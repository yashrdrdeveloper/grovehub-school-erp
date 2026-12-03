package impl

import (
	"context"
	"errors"
	"strings"

	eventconstants "grovehub/services/identity/internal/app/constants/events"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
)

func (service *RecoveryGuard) Login(ctx context.Context, input dto.Login, userAgent string) (authentication.SessionResult, error) {
	email := strings.ToLower(strings.TrimSpace(input.Identifier))
	account, err := service.accounts.FindByEmail(ctx, email)
	if err != nil || secrets.CheckProjectAccount(ctx, account.TenantID) != nil {
		return authentication.SessionResult{}, authentication.ErrInvalidCredentials
	}
	if account.Status != entity.Active {
		service.recordRejectedLogin(ctx, account, email)
		return authentication.SessionResult{}, authentication.ErrInvalidCredentials
	}
	if account.TenantID == nil || *account.TenantID == "" {
		return service.delegate.Login(ctx, input, userAgent)
	}
	tenant := *account.TenantID
	var result authentication.SessionResult
	err = service.locker.Run(ctx, tenant, func(tx context.Context) error {
		current, err := service.accounts.FindByEmail(tx, email)
		if err != nil || current.AccountID != account.AccountID || !secrets.IsEligibleRecoveryAccount(current, tenant) {
			return authentication.ErrInvalidCredentials
		}
		result, err = service.delegate.Login(tx, input, userAgent)
		if err != nil {
			return err
		}
		return service.record(tx, tenant, current.AccountID, eventconstants.LoginSucceeded)
	})
	if err != nil {
		if errors.Is(err, authentication.ErrInvalidCredentials) {
			service.recordRejectedLogin(ctx, account, email)
		}
		return authentication.SessionResult{}, err
	}
	return result, nil
}
