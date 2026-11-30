package tenant

import (
	"context"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session/internal/src/contracts"
)

func ActiveTenantCheck(lookup contracts.TenantStateLookup) contracts.TenantCheck {
	if lookup == nil {
		return nil
	}
	return func(ctx context.Context, tenant string) (int64, error) {
		state, err := lookup(ctx, tenant)
		if err != nil || !state.Active || state.Generation < 1 {
			return 0, contracts.ErrTenantDenied
		}
		return state.Generation, nil
	}
}

type tenantCheckKey struct{}

func WithTenantCheck(ctx context.Context, check contracts.TenantCheck) context.Context {
	if check == nil {
		return ctx
	}
	return context.WithValue(ctx, tenantCheckKey{}, check)
}

// TenantGeneration is called only with trusted tenant identity. Zero is
// reserved for isolated module/test use where no registry policy is configured.
func TenantGeneration(ctx context.Context, tenant string) (int64, error) {
	if ctx == nil || ctx.Err() != nil {
		return 0, contracts.ErrTenantDenied
	}
	if execution, ok := scope.From(ctx); ok {
		if scope.ValidateExecution(execution) != nil {
			return 0, contracts.ErrTenantDenied
		}
		switch execution.Target.Level {
		case scope.Project:
			state, err := ResolveTenantState(ctx, tenant)
			if err != nil || !state.Active {
				return 0, contracts.ErrTenantDenied
			}
			return state.Generation, nil
		case scope.Tenant:
			if tenant != execution.Target.TenantID {
				return 0, contracts.ErrTenantDenied
			}
			// Production installs the authoritative Registry lookup. Verify
			// the complete target rather than trusting a tenant-only check.
			if lookup, ok := ctx.Value(tenantStateLookupKey{}).(contracts.TenantStateLookup); ok && lookup != nil {
				state, err := ResolveTenantState(ctx, tenant)
				if err != nil || !state.Active {
					return 0, contracts.ErrTenantDenied
				}
				return state.Generation, nil
			}
		}
	}
	check, _ := ctx.Value(tenantCheckKey{}).(contracts.TenantCheck)
	if check == nil {
		return 0, nil
	}
	if tenant == "" {
		return 0, contracts.ErrTenantDenied
	}
	generation, err := check(ctx, tenant)
	if err != nil || generation < 1 {
		return 0, contracts.ErrTenantDenied
	}
	return generation, nil
}

func CheckTenant(ctx context.Context, tenant string) error {
	_, err := TenantGeneration(ctx, tenant)
	return err
}

// CheckTenantSession rejects sessions issued before any disable transition.
// Refresh and reauthentication must never replace the original generation.
func CheckTenantSession(ctx context.Context, tenant string, issued int64) error {
	generation, err := TenantGeneration(ctx, tenant)
	if err != nil {
		return err
	}
	if generation != 0 && issued != generation {
		return contracts.ErrTenantDenied
	}
	return nil
}

// CheckAccountTenant derives scope from the stored account, not request input.
func CheckAccountTenant(ctx context.Context, tenant *string) error {
	if tenant == nil {
		return CheckTenant(ctx, "")
	}
	return CheckTenant(ctx, *tenant)
}

// CheckAccountGeneration validates the original generation of a credential
// against the tenant derived from its stored account.
func CheckAccountGeneration(ctx context.Context, tenant *string, issued int64) error {
	if tenant == nil {
		return CheckTenantSession(ctx, "", issued)
	}
	return CheckTenantSession(ctx, *tenant, issued)
}

type tenantStateLookupKey struct{}

// WithTenantStateLookup installs the authoritative local Registry resolver.
func WithTenantStateLookup(ctx context.Context, lookup contracts.TenantStateLookup) context.Context {
	if ctx == nil || lookup == nil {
		return ctx
	}
	return WithTenantCheck(context.WithValue(ctx, tenantStateLookupKey{}, lookup), ActiveTenantCheck(lookup))
}

func ResolveTenantState(ctx context.Context, tenantID string) (contracts.TenantState, error) {
	if ctx == nil || ctx.Err() != nil || tenantID == "" {
		return contracts.TenantState{}, contracts.ErrTenantDenied
	}
	lookup, ok := ctx.Value(tenantStateLookupKey{}).(contracts.TenantStateLookup)
	if !ok || lookup == nil {
		return contracts.TenantState{}, contracts.ErrTenantDenied
	}
	state, err := lookup(ctx, tenantID)
	if err != nil || state.ProjectID == "" || state.Generation < 1 || ctx.Err() != nil {
		return contracts.TenantState{}, contracts.ErrTenantDenied
	}
	if execution, ok := scope.From(ctx); ok {
		if scope.ValidateExecution(execution) != nil {
			return contracts.TenantState{}, contracts.ErrTenantDenied
		}
		switch execution.Target.Level {
		case scope.Project:
			if execution.PrincipalType != scope.Workload || execution.CallerProjectID != execution.Target.ProjectID ||
				state.ProjectID != execution.Target.ProjectID {
				return contracts.TenantState{}, contracts.ErrTenantDenied
			}
		case scope.Tenant:
			if state.ProjectID != execution.Target.ProjectID || tenantID != execution.Target.TenantID {
				return contracts.TenantState{}, contracts.ErrTenantDenied
			}
		}
	}
	return state, nil
}
