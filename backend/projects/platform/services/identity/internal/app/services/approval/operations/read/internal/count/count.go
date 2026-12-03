package count

import (
	"context"
)

type Operation interface {
	Execute(ctx context.Context) (int64, error)
}
