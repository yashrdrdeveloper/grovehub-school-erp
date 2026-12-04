package discover

import (
	"context"

	dto "grovehub/services/identity/internal/app/dto/capability"
)

type Operation interface {
	Execute(ctx context.Context) (dto.Discovery, error)
}

// Gate describes execution admission without coupling discovery to approvals.
type Gate interface {
	Configured(ctx context.Context) bool
	Require(ctx context.Context) error
}
