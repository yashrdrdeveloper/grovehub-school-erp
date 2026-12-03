package require

import (
	"context"

	"grovehub/services/identity/internal/app/constants/permission"
)

type Operation interface {
	Execute(ctx context.Context, requested permission.Code) error
}
