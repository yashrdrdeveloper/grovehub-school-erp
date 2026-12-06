package impl

import (
	"context"

	"grovehub/libs/platform/bootstrap/internal/src/contracts"
)

type BootstrapRegistration[D any, R contracts.Runtime] struct {
	BuildRuntime func(context.Context, D) (R, error)
}

var _ contracts.Bootstrap[any, contracts.Runtime] = BootstrapRegistration[any, contracts.Runtime]{}

func NewRuntime[D any, R contracts.Runtime](build func(context.Context, D) (R, error)) contracts.Bootstrap[D, R] {
	return BootstrapRegistration[D, R]{BuildRuntime: build}
}

func (registration BootstrapRegistration[D, R]) Build(ctx context.Context, dependencies D) (R, error) {
	if registration.BuildRuntime == nil {
		var zero R
		return zero, contracts.ErrMissingBuilder
	}
	return registration.BuildRuntime(ctx, dependencies)
}
