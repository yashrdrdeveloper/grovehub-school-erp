package require

import (
	"context"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

type Operation interface {
	Execute(ctx context.Context, requested authconstants.PermissionCode) error
}
