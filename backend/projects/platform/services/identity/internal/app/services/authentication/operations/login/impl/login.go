package impl

import (
	"context"
	"errors"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"time"

	coreannotation "grovehub/libs/core/annotation"
	coreid "grovehub/libs/core/id"
	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/entity"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	accountmembership "grovehub/services/identity/internal/app/repository/accountmembership"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	auth "grovehub/services/identity/internal/app/services/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/login"
	credential "grovehub/services/identity/internal/app/services/credential"
	authvalidator "grovehub/services/identity/internal/app/validators/authentication"
)

type LoginOperation struct {
	accounts    accountrepo.Repository
	memberships accountmembership.Repository
	tenantState platformsession.TenantStateLookup
	sessions    sessionrepo.Repository
	credentials credential.Service
	validator   authvalidator.Validator
}

var _ login.Operation = (*LoginOperation)(nil)

func New(accounts accountrepo.Repository, memberships accountmembership.Repository, tenantState platformsession.TenantStateLookup, sessions sessionrepo.Repository, credentials credential.Service, validator authvalidator.Validator) login.Operation {
	return &LoginOperation{accounts: accounts, memberships: memberships, tenantState: tenantState, sessions: sessions, credentials: credentials, validator: validator}
}

func (operation *LoginOperation) Login(ctx context.Context, input authdto.Login, userAgent string) (auth.SessionResult, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.accounts) || utils.IsNull(operation.memberships) || operation.tenantState == nil || utils.IsNull(operation.sessions) || utils.IsNull(operation.credentials) || utils.IsNull(operation.validator) {
		return auth.SessionResult{}, auth.ErrInvalidCredentials
	}
	validated, err := coreannotation.Process(input, operation.validator.LoginRules())
	if err != nil {
		return auth.SessionResult{}, err
	}
	input = validated
	identifier := input.Identifier

	if input.ProjectID == "" {
		return auth.SessionResult{}, auth.ErrInvalidCredentials
	}
	account, err := operation.accounts.FindByEmail(ctx, identifier)
	if err != nil || utils.IsNotEqual(account.Status, domainconstants.Active) {
		return auth.SessionResult{}, auth.ErrInvalidCredentials
	}
	contextTenantState := platformsession.TenantStateLookup(func(ctx context.Context, tenantID string) (platformsession.TenantState, error) {
		return platformsession.ResolveTenantState(ctx, tenantID)
	})
	tenant, err := tenantForProject(ctx, operation.memberships, contextTenantState, account.AccountID, input.ProjectID)
	if err != nil {
		return auth.SessionResult{}, auth.ErrInvalidCredentials
	}
	valid, err := operation.credentials.Verify(ctx, account.AccountID, input.Password)
	if err != nil || !valid {
		return auth.SessionResult{}, auth.ErrInvalidCredentials
	}

	generation, err := platformsession.TenantGeneration(ctx, tenant)
	if err != nil {
		return auth.SessionResult{}, auth.ErrInvalidCredentials
	}

	access, err := secrets.NewSecret(authconstants.AccessSecretBytes)
	if err != nil {
		return auth.SessionResult{}, err
	}
	refresh, err := secrets.NewSecret(authconstants.RefreshSecretBytes)
	if err != nil {
		return auth.SessionResult{}, err
	}
	accessHash, err := secrets.Digest(access, authconstants.AccessSecretBytes)
	if err != nil {
		return auth.SessionResult{}, err
	}
	refreshHash, err := secrets.Digest(refresh, authconstants.RefreshSecretBytes)
	if err != nil {
		return auth.SessionResult{}, err
	}
	sessionID, err := coreid.NewUUIDv7()
	if err != nil {
		return auth.SessionResult{}, err
	}

	if len(userAgent) > authconstants.UserAgentMaxBytes {
		userAgent = userAgent[:authconstants.UserAgentMaxBytes]
	}
	now := time.Now().UTC()
	session := entity.Session{
		SessionID:         sessionID,
		SessionGeneration: generation,
		AccountID:         account.AccountID,
		TenantID:          &tenant,
		AccessHash:        accessHash,
		RefreshHash:       refreshHash,
		AccessExpiresAt:   now.Add(authconstants.AccessLifetime),
		RefreshExpiresAt:  now.Add(authconstants.RefreshLifetime),
		ReauthenticatedAt: &now,
		UserAgent:         &userAgent,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := operation.sessions.Create(ctx, session); err != nil {
		if errors.Is(err, sessionrepo.ErrInvalidSession) {
			return auth.SessionResult{}, auth.ErrInvalidCredentials
		}
		return auth.SessionResult{}, err
	}

	return auth.SessionResult{
		Data: authdto.LoginResult{
			AccountID:     account.AccountID,
			PersonGID:     account.PersonGID,
			SessionID:     sessionID,
			ExpiresIn:     authconstants.AccessMaxAge,
			RequiresSetup: false,
		},
		Cookies: auth.Cookies{Access: access, Refresh: refresh},
	}, nil
}
