package access

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
)

// NewRegistryTenantState binds existing session consumers to a configured
// Registry project. No school route, static workload key or remote fallback
// is involved; the Registry reads current ownership and generation directly.
func NewRegistryTenantState(projectID string, client authorization.Client) (session.TenantStateLookup, error) {
	if client == nil || utils.ValidateUUID(projectID) != nil {
		return nil, session.ErrTenantDenied
	}

	return session.BindProjectTenantState(projectID, func(ctx context.Context, projectID, tenantID string) (session.TenantState, error) {
		if utils.ValidateUUID(tenantID) != nil {
			return session.TenantState{}, session.ErrTenantDenied
		}

		value, err := client.TenantState(ctx, projectID, tenantID)
		if err != nil {
			return session.TenantState{}, session.ErrTenantDenied
		}

		return session.TenantState{
			ProjectID:  projectID,
			Generation: value.SessionGeneration,
			Active:     value.Active,
		}, nil
	})
}
