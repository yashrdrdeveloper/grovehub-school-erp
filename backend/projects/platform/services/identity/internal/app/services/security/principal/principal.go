package principal

import (
	"context"
	"errors"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
)

type Principal = platformsession.Principal

var (
	ErrAuthenticationRequired       = errors.New("authentication required")
	ErrAdminForbidden               = errors.New("admin access forbidden")
	ErrTenantForbidden              = errors.New("tenant access forbidden")
	ErrRecentAuthenticationRequired = errors.New("recent authentication required")
)

func With(ctx context.Context, principal Principal) context.Context {
	return platformsession.WithPrincipal(ctx, principal)
}

func From(ctx context.Context) (Principal, bool) {
	return platformsession.PrincipalFrom(ctx)
}

func Require(ctx context.Context) (Principal, error) {
	if utils.IsNull(ctx) {
		return Principal{}, ErrAuthenticationRequired
	}
	principal, ok := From(ctx)
	if !ok {
		return Principal{}, ErrAuthenticationRequired
	}
	return principal, nil
}

func RequireAdmin(ctx context.Context) (Principal, error) {
	principal, err := Require(ctx)
	if err != nil {
		return Principal{}, err
	}
	if !principal.Admin || utils.IsEmpty(principal.TenantID) {
		return Principal{}, ErrAdminForbidden
	}
	return principal, nil
}
