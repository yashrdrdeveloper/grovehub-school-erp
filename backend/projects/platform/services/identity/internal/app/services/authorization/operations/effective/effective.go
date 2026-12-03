package effective

import (
	"context"

	"grovehub/services/identity/internal/app/constants/permission"
)

type Operation interface {
	Execute(ctx context.Context) ([]permission.Code, error)
}
