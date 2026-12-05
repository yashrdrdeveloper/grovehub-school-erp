package impl

import (
	"context"
	"errors"

	"grovehub/services/identity/client/permissions"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	identityauthorization "grovehub/services/identity/internal/app/services/authorization"
)

var ErrInvalidCheck = errors.New("invalid permission check")

type client struct{ authorizer identityauthorization.Service }

var _ permissions.Client = (*client)(nil)

func New(authorizer identityauthorization.Service) permissions.Client {
	return &client{authorizer: authorizer}
}

func (c *client) Check(ctx context.Context, request permissions.CheckRequest) (permissions.CheckResponse, error) {
	if c == nil || c.authorizer == nil || ctx == nil || ctx.Err() != nil || len(request.Permissions) == 0 || len(request.Permissions) > 100 {
		return permissions.CheckResponse{}, ErrInvalidCheck
	}
	response := permissions.CheckResponse{Permissions: make([]permissions.Decision, 0, len(request.Permissions))}
	for _, rawCode := range request.Permissions {
		decision := permissions.Decision{Code: rawCode}
		if rawCode != "" {
			err := c.authorizer.Require(ctx, authconstants.PermissionCode(rawCode))
			switch {
			case err == nil:
				decision.Allowed = true
			case errors.Is(err, identityauthorization.ErrForbidden):
				decision.Allowed = false
			default:
				return permissions.CheckResponse{}, err
			}
		}
		response.Permissions = append(response.Permissions, decision)
	}
	return response, nil
}
