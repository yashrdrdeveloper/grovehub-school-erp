package principal

import (
	"context"
	"errors"
	"time"

	"grovehub/libs/platform/scope"
	schoolgateway "grovehub/libs/platform/session"
)

type Principal = schoolgateway.Principal

var (
	ErrAuthenticationRequired       = errors.New("authentication required")
	ErrAdminForbidden               = errors.New("admin access forbidden")
	ErrTenantForbidden              = errors.New("tenant access forbidden")
	ErrRecentAuthenticationRequired = errors.New("recent authentication required")
)

func With(ctx context.Context, principal Principal) context.Context {
	return schoolgateway.WithPrincipal(ctx, principal)
}

func From(ctx context.Context) (Principal, bool) {
	return schoolgateway.PrincipalFrom(ctx)
}

func Require(ctx context.Context) (Principal, error) {
	principal, ok := From(ctx)
	if !ok {
		return Principal{}, ErrAuthenticationRequired
	}
	return principal, nil
}

// RequireTenant enforces authenticated membership and exact delegated ownership.
// The caller must still enforce the operation's RBAC permission.
func RequireTenant(ctx context.Context) (Principal, error) {
	actor, err := Require(ctx)
	if err != nil {
		return Principal{}, err
	}
	if actor.TenantID == "" {
		return Principal{}, ErrTenantForbidden
	}
	if execution, ok := scope.From(ctx); ok {
		if scope.ValidateExecution(execution) != nil || execution.Target.Level != scope.Tenant ||
			execution.PrincipalType != scope.User || execution.Target.ProjectID != actor.ProjectID ||
			execution.Target.TenantID != actor.TenantID || execution.PrincipalID != actor.AccountID ||
			execution.SessionID != actor.SessionID || execution.CallerProjectID != actor.ProjectID {
			return Principal{}, ErrTenantForbidden
		}
	}
	return actor, nil
}

func RequireAdmin(ctx context.Context) (Principal, error) {
	principal, err := Require(ctx)
	if err != nil {
		return Principal{}, err
	}
	if !principal.Admin || principal.TenantID == "" {
		return Principal{}, ErrAdminForbidden
	}
	return principal, nil
}

func Recent(ctx context.Context, maxAge time.Duration) error {
	principal, err := Require(ctx)
	if err != nil {
		return err
	}
	if principal.AuthenticatedAt.IsZero() || time.Since(principal.AuthenticatedAt) > maxAge {
		return ErrRecentAuthenticationRequired
	}
	return nil
}
