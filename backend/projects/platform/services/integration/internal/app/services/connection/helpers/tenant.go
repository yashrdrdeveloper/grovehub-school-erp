package helpers

import (
	"context"

	"grovehub/libs/platform/scope"
	schoolgateway "grovehub/libs/platform/session"
)

type tenantStateKey struct{}

// WithTenantState installs the configured lookup, not caller-provided headers.
func WithTenantState(ctx context.Context, lookup schoolgateway.TenantStateLookup) context.Context {
	if lookup == nil || ctx == nil {
		return ctx
	}
	ctx = schoolgateway.WithTenantStateLookup(ctx, lookup)
	return context.WithValue(ctx, tenantStateKey{}, lookup)
}

func TenantActive(ctx context.Context, tenant string) (bool, error) {
	if ctx == nil || ctx.Err() != nil || tenant == "" {
		return false, schoolgateway.ErrTenantDenied
	}
	if lookup, ok := ctx.Value(tenantStateKey{}).(schoolgateway.TenantStateLookup); ok {
		state, err := lookup(ctx, tenant)
		if err != nil {
			return false, err
		}
		if state.Generation < 1 || ctx.Err() != nil {
			return false, schoolgateway.ErrTenantDenied
		}
		return state.Active, nil
	}
	_, err := schoolgateway.TenantGeneration(ctx, tenant)
	return err == nil, err
}

// RequireTenantGeneration enforces the live registry state and any verified
// principal or execution target. Trusted local workers may have neither.
func RequireTenantGeneration(ctx context.Context, tenant string) (int64, error) {
	if ctx == nil || ctx.Err() != nil || tenant == "" {
		return 0, ErrConnectionInactive
	}
	execution, scoped := scope.From(ctx)
	actor, authenticated := schoolgateway.PrincipalFrom(ctx)
	if scoped && (scope.ValidateExecution(execution) != nil ||
		execution.Target.Level != scope.Tenant || execution.Target.TenantID != tenant) {
		return 0, ErrConnectionInactive
	}
	if authenticated && actor.TenantID != tenant {
		return 0, ErrConnectionInactive
	}

	var generation int64
	if scoped || (authenticated && actor.ProjectID != "") {
		state, err := schoolgateway.ResolveTenantState(ctx, tenant)
		if err != nil || !state.Active || (scoped && execution.Target.ProjectID != state.ProjectID) ||
			(authenticated && actor.ProjectID != "" && actor.ProjectID != state.ProjectID) {
			return 0, ErrConnectionInactive
		}
		generation = state.Generation
	} else {
		var err error
		generation, err = schoolgateway.TenantGeneration(ctx, tenant)
		if err != nil {
			return 0, ErrConnectionInactive
		}
	}

	if ctx.Err() != nil || (authenticated && generation != 0 && actor.SessionGeneration != generation) {
		return 0, ErrConnectionInactive
	}
	return generation, nil
}

func RequireSameGeneration(ctx context.Context, tenant string, issued int64) error {
	generation, err := RequireTenantGeneration(ctx, tenant)
	if err != nil {
		return err
	}
	if generation != issued {
		return ErrConnectionInactive
	}
	return nil
}
