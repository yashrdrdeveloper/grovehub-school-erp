package helpers

import (
	"context"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func Authorize(ctx context.Context, authorizer authorization.Service, code authconstants.PermissionCode) (principal.Principal, error) {
	if utils.IsNull(ctx) {
		return principal.Principal{}, principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return principal.Principal{}, err
	}
	if utils.IsNull(authorizer) {
		return principal.Principal{}, authorization.ErrUnavailable
	}
	if err := authorizer.Require(ctx, code); err != nil {
		return principal.Principal{}, err
	}
	return actor, nil
}
