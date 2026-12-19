package impl

import (
	"context"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	accountmembership "grovehub/services/identity/internal/app/repository/accountmembership"
)

func tenantForProject(ctx context.Context, memberships accountmembership.Repository, tenantState platformsession.TenantStateLookup, accountID, projectID string) (string, error) {
	if utils.IsNull(ctx) || utils.IsNull(memberships) || tenantState == nil || accountID == "" || projectID == "" {
		return "", nil
	}
	values, err := memberships.ListByAccountID(ctx, accountID)
	if err != nil {
		return "", err
	}
	var tenantID string
	for _, membership := range values {
		if utils.IsNotEqual(membership.Status, string(domainconstants.Active)) {
			continue
		}
		state, stateErr := tenantState(ctx, membership.TenantID)
		if stateErr != nil || !state.Active || utils.IsNotEqual(state.ProjectID, projectID) {
			continue
		}
		if tenantID != "" {
			return "", accountmembership.ErrNotFound
		}
		tenantID = membership.TenantID
	}
	if tenantID == "" {
		return "", accountmembership.ErrNotFound
	}
	return tenantID, nil
}
