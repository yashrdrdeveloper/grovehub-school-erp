package tenant

import (
	"context"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session/internal/src/contracts"
)

// ProjectTenantStateLookup resolves tenant state using both ownership identifiers.
type ProjectTenantStateLookup func(context.Context, string, string) (contracts.TenantState, error)

// LookupScopedTenant validates the complete ownership target and fails closed
// when the authoritative lookup cannot provide a valid session generation.
// Disabled tenants still have a generation; callers must check Active.
func LookupScopedTenant(ctx context.Context, lookup ProjectTenantStateLookup, target scope.Target) (contracts.TenantState, error) {
	if ctx == nil || ctx.Err() != nil || lookup == nil ||
		target.Level != scope.Tenant || scope.ValidateTarget(target) != nil {
		return contracts.TenantState{}, contracts.ErrTenantDenied
	}

	state, err := lookup(ctx, target.ProjectID, target.TenantID)
	if err != nil || ctx.Err() != nil || state.Generation < 1 {
		return contracts.TenantState{}, contracts.ErrTenantDenied
	}

	return state, nil
}

// BindProjectTenantState adapts existing tenant-only session consumers to
// one explicitly configured project. It never derives ownership from headers
// or an arbitrary caller-supplied project ID.
func BindProjectTenantState(projectID string, lookup ProjectTenantStateLookup) (contracts.TenantStateLookup, error) {
	if lookup == nil || scope.ValidateTarget(scope.Target{Level: scope.Project, ProjectID: projectID}) != nil {
		return nil, contracts.ErrTenantDenied
	}

	return func(ctx context.Context, tenantID string) (contracts.TenantState, error) {
		return LookupScopedTenant(ctx, lookup, scope.Target{
			Level: scope.Tenant, ProjectID: projectID, TenantID: tenantID,
		})
	}, nil
}

// CheckScopedTenantSession rejects inactive targets and credentials issued
// before the current generation. Unlike legacy isolated-module checks,
// a missing lookup is always a denial.
func CheckScopedTenantSession(ctx context.Context, lookup ProjectTenantStateLookup, target scope.Target, issued int64) error {
	if issued < 1 {
		return contracts.ErrTenantDenied
	}

	state, err := LookupScopedTenant(ctx, lookup, target)
	if err != nil || !state.Active || state.Generation != issued {
		return contracts.ErrTenantDenied
	}

	return nil
}
