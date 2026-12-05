package effective

import (
	"context"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

type Operation interface {
	Execute(ctx context.Context) ([]authconstants.PermissionCode, error)
}
