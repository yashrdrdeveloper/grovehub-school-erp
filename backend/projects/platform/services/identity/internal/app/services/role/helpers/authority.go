package helpers

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func Authorize(ctx context.Context, authorizer authorization.Service, code permission.Code) (principal.Principal, error) {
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
