package helpers

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
)

// ResolveActiveTenant requires the requested tenant to be active and owned by the project.
func ResolveActiveTenant(ctx context.Context, tenantID string, projectID string) (session.TenantState, error) {
	state, err := session.ResolveTenantState(ctx, tenantID)
	if err != nil || !state.Active || utils.IsNotEqual(state.ProjectID, projectID) {
		return session.TenantState{}, scope.ErrDenied
	}
	return state, nil
}

// RequireTenantGeneration repeats the ownership check under the tenant lock.
func RequireTenantGeneration(ctx context.Context, tenantID string, projectID string, generation int64) (session.TenantState, error) {
	state, err := ResolveActiveTenant(ctx, tenantID, projectID)
	if err != nil || utils.IsNotEqual(state.Generation, generation) {
		return session.TenantState{}, scope.ErrDenied
	}
	return state, nil
}
