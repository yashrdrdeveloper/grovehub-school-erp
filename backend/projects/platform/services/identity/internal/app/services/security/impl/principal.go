package impl

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/entity"
	security "grovehub/services/identity/internal/app/services/security"
)

func (verifier *Verifier) principalForSession(ctx context.Context, session entity.Session) (platformsession.Principal, error) {
	account, err := verifier.accounts.FindByID(ctx, session.AccountID)
	if err != nil || utils.IsNotEqual(account.AccountID, session.AccountID) || utils.IsNotEqual(account.Status, domainconstants.Active) {
		return platformsession.Principal{}, security.ErrInactiveAccount
	}

	tenantID := ""
	if utils.IsNotNull(account.TenantID) {
		tenantID = *account.TenantID
	}

	projectID := ""
	if utils.IsNotEmpty(tenantID) {
		state, err := platformsession.ResolveTenantState(ctx, tenantID)
		if err != nil || !state.Active || utils.IsNotEqual(state.Generation, session.SessionGeneration) {
			return platformsession.Principal{}, platformsession.ErrTenantDenied
		}
		projectID = state.ProjectID
	}
	authenticatedAt := session.CreatedAt
	if utils.IsNotNull(session.ReauthenticatedAt) {
		authenticatedAt = *session.ReauthenticatedAt
	}

	return platformsession.Principal{
		ProjectID:         projectID,
		AccountID:         account.AccountID,
		PersonGID:         account.PersonGID,
		TenantID:          tenantID,
		SessionID:         session.SessionID,
		SessionGeneration: session.SessionGeneration,
		Admin:             verifier.adminIDs[account.AccountID],
		AuthenticatedAt:   authenticatedAt,
	}, nil
}
