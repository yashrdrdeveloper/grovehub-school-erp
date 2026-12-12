package helpers

import (
	"context"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	authorizationconstants "grovehub/services/integration/internal/app/constants/authorization"
	integrationownership "grovehub/services/integration/internal/app/helpers"
	"grovehub/services/integration/internal/app/repository/connection"
)

func RequireConnectionOwner(ctx context.Context, tenant string, allowCallback bool) error {
	if err := integrationownership.Check(ctx, tenant, allowCallback); err != nil {
		return connection.ErrConnectionNotFound
	}
	return nil
}

// RequireActorOwnsConnection enforces actor-owned connection access after the
// tenant-scoped row has been loaded. Internal non-actor entry points retain
// their separately verified workload/system policy.
func RequireActorOwnsConnection(ctx context.Context, ownerGID string) error {
	actor, ok := session.PrincipalFrom(ctx)
	if ok && (ownerGID == "" || actor.PersonGID != ownerGID) {
		return connection.ErrConnectionNotFound
	}
	return nil
}

type tenantStateKey struct{}

// WithTenantState installs the configured lookup, not caller-provided headers.
func WithTenantState(ctx context.Context, lookup session.TenantStateLookup) context.Context {
	if lookup == nil || ctx == nil {
		return ctx
	}
	ctx = session.WithTenantStateLookup(ctx, lookup)
	return context.WithValue(ctx, tenantStateKey{}, lookup)
}

func TenantActive(ctx context.Context, tenant string) (bool, error) {
	if ctx == nil || ctx.Err() != nil || tenant == "" {
		return false, session.ErrTenantDenied
	}
	if lookup, ok := ctx.Value(tenantStateKey{}).(session.TenantStateLookup); ok {
		state, err := lookup(ctx, tenant)
		if err != nil {
			return false, err
		}
		if state.Generation < 1 || ctx.Err() != nil {
			return false, session.ErrTenantDenied
		}
		return state.Active, nil
	}
	_, err := session.TenantGeneration(ctx, tenant)
	return err == nil, err
}

// RequireTenantGeneration enforces the live registry state and any verified
// principal or execution target. Trusted local workers may have neither.
func RequireTenantGeneration(ctx context.Context, tenant string) (int64, error) {
	if ctx == nil || ctx.Err() != nil || tenant == "" {
		return 0, ErrConnectionInactive
	}
	execution, scoped := scope.From(ctx)
	actor, authenticated := session.PrincipalFrom(ctx)
	if scoped && (scope.ValidateExecution(execution) != nil ||
		execution.Target.Level != scope.Tenant || execution.Target.TenantID != tenant) {
		return 0, ErrConnectionInactive
	}
	if authenticated && actor.TenantID != tenant {
		return 0, ErrConnectionInactive
	}

	var generation int64
	if scoped || (authenticated && actor.ProjectID != "") {
		state, err := session.ResolveTenantState(ctx, tenant)
		if err != nil || !state.Active || (scoped && execution.Target.ProjectID != state.ProjectID) ||
			(authenticated && actor.ProjectID != "" && actor.ProjectID != state.ProjectID) {
			return 0, ErrConnectionInactive
		}
		generation = state.Generation
	} else {
		var err error
		generation, err = session.TenantGeneration(ctx, tenant)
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

// RequireOAuthCallbackGeneration is the narrow project-scoped callback check.
// The general tenant guard must not accept project-scoped executions.
func RequireOAuthCallbackGeneration(ctx context.Context, tenant string, issuedProject *string, issuedGeneration int64) error {
	if ctx == nil || ctx.Err() != nil {
		return ErrConnectionInactive
	}
	execution, scoped := scope.From(ctx)
	if !scoped {
		return RequireSameGeneration(ctx, tenant, issuedGeneration)
	}
	if scope.ValidateExecution(execution) != nil || execution.Target.Level != scope.Project ||
		execution.PrincipalType != scope.Workload || execution.Capability != authorizationconstants.OAuthCallbackCapability ||
		execution.CallerProjectID != execution.Target.ProjectID || issuedProject == nil ||
		*issuedProject != execution.Target.ProjectID || issuedGeneration < 1 {
		return ErrConnectionInactive
	}
	state, err := session.ResolveTenantState(ctx, tenant)
	if err != nil || !state.Active || state.ProjectID != *issuedProject || state.Generation != issuedGeneration || ctx.Err() != nil {
		return ErrConnectionInactive
	}
	return nil
}
