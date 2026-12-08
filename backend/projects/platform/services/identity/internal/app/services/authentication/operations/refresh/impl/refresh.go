package impl

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"time"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	authdto "grovehub/services/identity/internal/app/dto/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	auth "grovehub/services/identity/internal/app/services/authentication"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	"grovehub/services/identity/internal/app/services/authentication/operations/refresh"
)

type RefreshOperation struct {
	accounts accountrepo.Repository
	sessions sessionrepo.Repository
}

var _ refresh.Operation = (*RefreshOperation)(nil)

func New(accounts accountrepo.Repository, sessions sessionrepo.Repository) refresh.Operation {
	return &RefreshOperation{accounts: accounts, sessions: sessions}
}

func (operation *RefreshOperation) Execute(ctx context.Context, token string) (auth.RefreshResult, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.accounts) || utils.IsNull(operation.sessions) {
		return auth.RefreshResult{}, auth.ErrInvalidRefreshToken
	}
	hash, err := secrets.Digest(token, authconstants.RefreshSecretBytes)
	if err != nil {
		return auth.RefreshResult{}, auth.ErrInvalidRefreshToken
	}

	session, err := operation.sessions.FindRefresh(ctx, hash, time.Now().UTC())
	if err != nil {
		return auth.RefreshResult{}, auth.ErrInvalidRefreshToken
	}
	account, err := operation.accounts.FindByID(ctx, session.AccountID)
	if err != nil || utils.IsNotEqual(account.Status, domainconstants.Active) {
		return auth.RefreshResult{}, auth.ErrInvalidRefreshToken
	}

	tenant := utils.NullableString(account.TenantID)
	if platformsession.CheckTenantSession(ctx, tenant, session.SessionGeneration) != nil {
		return auth.RefreshResult{}, auth.ErrInvalidRefreshToken
	}

	access, err := secrets.NewSecret(authconstants.AccessSecretBytes)
	if err != nil {
		return auth.RefreshResult{}, err
	}
	refresh, err := secrets.NewSecret(authconstants.RefreshSecretBytes)
	if err != nil {
		return auth.RefreshResult{}, err
	}
	accessHash, err := secrets.Digest(access, authconstants.AccessSecretBytes)
	if err != nil {
		return auth.RefreshResult{}, err
	}
	refreshHash, err := secrets.Digest(refresh, authconstants.RefreshSecretBytes)
	if err != nil {
		return auth.RefreshResult{}, err
	}

	now := time.Now().UTC()
	rotated := session
	rotated.AccessHash = accessHash
	rotated.RefreshHash = refreshHash
	rotated.AccessExpiresAt = now.Add(authconstants.AccessLifetime)
	rotated.UpdatedAt = now
	if err := operation.sessions.Rotate(ctx, rotated, hash); err != nil {
		return auth.RefreshResult{}, auth.ErrInvalidRefreshToken
	}

	return auth.RefreshResult{
		Data: authdto.RefreshResult{
			SessionID: session.SessionID,
			ExpiresIn: authconstants.AccessMaxAge,
			Refreshed: true,
		},
		Cookies: auth.Cookies{Access: access, Refresh: refresh},
	}, nil
}
