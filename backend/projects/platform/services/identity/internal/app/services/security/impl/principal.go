package impl

import (
	"context"
	"errors"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/entity"
)

func (verifier *Verifier) principalForSession(ctx context.Context, session entity.Session) (platformsession.Principal, error) {
	account, err := verifier.accounts.FindByID(ctx, session.AccountID)
	if err != nil || utils.IsNotEqual(account.AccountID, session.AccountID) || utils.IsNotEqual(account.Status, entity.Active) {
		return platformsession.Principal{}, errors.New("account is not active")
	}

	tenantID := ""
	if account.TenantID != nil {
		tenantID = *account.TenantID
	}

	projectID := ""
	if utils.IsNotEmpty(tenantID) {
		state, err := platformsession.ResolveTenantState(ctx, tenantID)
		if err != nil || !state.Active || state.Generation != session.SessionGeneration {
			return platformsession.Principal{}, platformsession.ErrTenantDenied
		}
		projectID = state.ProjectID
	}
	authenticatedAt := session.CreatedAt
	if session.ReauthenticatedAt != nil {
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
