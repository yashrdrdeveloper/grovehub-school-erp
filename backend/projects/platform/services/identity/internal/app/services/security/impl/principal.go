package impl

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/accountmembership"
	security "grovehub/services/identity/internal/app/services/security"
)

func (verifier *Verifier) principalForSession(ctx context.Context, session entity.Session) (platformsession.Principal, error) {
	account, err := verifier.accounts.FindByID(ctx, session.AccountID)
	if err != nil || utils.IsNotEqual(account.AccountID, session.AccountID) || utils.IsNotEqual(account.Status, domainconstants.Active) {
		return platformsession.Principal{}, security.ErrInactiveAccount
	}

	tenantID := ""
	if utils.IsNotNull(session.TenantID) {
		tenantID = *session.TenantID
	}

	projectID := ""
	if utils.IsNotEmpty(tenantID) {
		membership, membershipErr := verifier.memberships.Find(ctx, tenantID, account.AccountID)
		if membershipErr != nil || utils.IsNotEqual(membership.Status, string(domainconstants.Active)) {
			return platformsession.Principal{}, security.ErrInactiveAccount
		}
		state, err := verifier.tenantState(ctx, tenantID)
		if err != nil || !state.Active || utils.IsNotEqual(state.Generation, session.SessionGeneration) {
			return platformsession.Principal{}, platformsession.ErrTenantDenied
		}
		projectID = state.ProjectID
	} else {
		return platformsession.Principal{}, accountmembership.ErrNotFound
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
