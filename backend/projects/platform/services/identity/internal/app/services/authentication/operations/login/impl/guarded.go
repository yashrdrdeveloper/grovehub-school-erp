package impl

import (
	"context"
	"errors"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"log/slog"
	"strings"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	authenticationevents "grovehub/services/identity/internal/app/events/producers/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	accountmembership "grovehub/services/identity/internal/app/repository/accountmembership"
	"grovehub/services/identity/internal/app/services/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/login"
	"grovehub/services/identity/internal/app/services/authorization/authority"
)

type Guarded struct {
	base        login.Operation
	accounts    accountrepo.Repository
	memberships accountmembership.Repository
	tenantState platformsession.TenantStateLookup
	locker      authority.Locker
	audit       authenticationevents.Recorder
}

var _ login.Operation = (*Guarded)(nil)

func NewGuarded(base login.Operation, accounts accountrepo.Repository, memberships accountmembership.Repository, tenantState platformsession.TenantStateLookup, locker authority.Locker, audit authenticationevents.Recorder) login.Operation {
	return &Guarded{base: base, accounts: accounts, memberships: memberships, tenantState: tenantState, locker: locker, audit: audit}
}

func (operation *Guarded) Login(ctx context.Context, input dto.Login, userAgent string) (authentication.SessionResult, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.base) || utils.IsNull(operation.accounts) || utils.IsNull(operation.memberships) || operation.tenantState == nil || utils.IsNull(operation.locker) {
		return authentication.SessionResult{}, authentication.ErrInvalidCredentials
	}
	if input.ProjectID == "" {
		return authentication.SessionResult{}, authentication.ErrInvalidCredentials
	}
	requestContext := ctx
	requestTenantState := func(_ context.Context, tenantID string) (platformsession.TenantState, error) {
		return operation.tenantState(requestContext, tenantID)
	}
	ctx = platformsession.WithTenantStateLookup(ctx, requestTenantState)
	email := strings.ToLower(strings.TrimSpace(input.Identifier))
	account, err := operation.accounts.FindByEmail(ctx, email)
	if err != nil {
		return authentication.SessionResult{}, authentication.ErrInvalidCredentials
	}
	tenant, err := tenantForProject(ctx, operation.memberships, operation.tenantState, account.AccountID, input.ProjectID)
	if err != nil {
		return authentication.SessionResult{}, authentication.ErrInvalidCredentials
	}
	input.TenantID = tenant
	tenantPointer := &tenant
	account.TenantID = tenantPointer
	if utils.IsNotEqual(account.Status, domainconstants.Active) {
		secrets.RecordRejectedLogin(ctx, operation.accounts, operation.locker, operation.audit, account, email)
		return authentication.SessionResult{}, authentication.ErrInvalidCredentials
	}
	var result authentication.SessionResult
	err = operation.locker.Run(ctx, tenant, func(tx context.Context) error {
		current, err := operation.accounts.FindByEmail(tx, email)
		currentMembership, membershipErr := operation.memberships.Find(tx, tenant, current.AccountID)
		current.TenantID = &tenant
		if err != nil || membershipErr != nil || utils.IsNotEqual(current.AccountID, account.AccountID) ||
			utils.IsNotEqual(currentMembership.Status, string(domainconstants.Active)) || !secrets.IsEligibleRecoveryAccount(current, tenant) {
			return authentication.ErrInvalidCredentials
		}
		result, err = operation.base.Login(tx, input, userAgent)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, authentication.ErrInvalidCredentials) {
			secrets.RecordRejectedLogin(ctx, operation.accounts, operation.locker, operation.audit, account, email)
		}
		return authentication.SessionResult{}, err
	}
	if err := secrets.RecordActivity(ctx, operation.audit, tenant, account.AccountID, eventconstants.LoginSucceeded); err != nil {
		slog.WarnContext(ctx, authconstants.AuthenticationFailureAuditUnavailableMessage, authconstants.RejectedAuditOperationLogKey, eventconstants.LoginSucceeded)
	}
	return result, nil
}
