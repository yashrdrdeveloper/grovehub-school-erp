package impl

import (
	"context"
	"errors"
	"fmt"

	"grovehub/libs/platform/bootstrap/internal/src/contracts"
	routehelpers "grovehub/libs/platform/bootstrap/internal/src/helpers/routes"
	"grovehub/libs/platform/bootstrap/internal/src/operations/lifecycle"
)

type lifecycleOperation struct{}

var _ lifecycle.Operation = (*lifecycleOperation)(nil)

func New() lifecycle.Operation { return &lifecycleOperation{} }

func (*lifecycleOperation) BuildAll(ctx context.Context, entries []contracts.Entry) ([]contracts.Runtime, error) {
	seen := make(map[string]struct{}, len(entries))
	runtimes := make([]contracts.Runtime, 0, len(entries))
	for _, entry := range entries {
		if entry.Name == "" || entry.Build == nil {
			return closeRuntimes(ctx, runtimes, errors.New("service bootstrap entry is incomplete"))
		}
		if _, exists := seen[entry.Name]; exists {
			return closeRuntimes(ctx, runtimes, fmt.Errorf("%w: %s", contracts.ErrDuplicateService, entry.Name))
		}
		seen[entry.Name] = struct{}{}
		runtime, err := entry.Build(ctx)
		if err != nil {
			return closeRuntimes(ctx, runtimes, fmt.Errorf("build %s: %w", entry.Name, err))
		}
		if runtime == nil {
			return closeRuntimes(ctx, runtimes, fmt.Errorf("build %s: nil runtime", entry.Name))
		}
		runtimes = append(runtimes, runtime)
	}
	return runtimes, nil
}

func (*lifecycleOperation) CollectRoutes(runtimes []contracts.Runtime) (contracts.Routes, error) {
	var routes contracts.Routes
	for _, runtime := range runtimes {
		if runtime == nil {
			return nil, errors.New("nil service runtime")
		}
		routes = append(routes, runtime.Routes()...)
	}
	if err := routehelpers.Validate(routes); err != nil {
		return nil, err
	}
	return routes, nil
}

func (*lifecycleOperation) StartAll(ctx context.Context, runtimes []contracts.Runtime) error {
	for index, runtime := range runtimes {
		if err := runtime.Start(ctx); err != nil {
			return fmt.Errorf("start service runtime %d: %w", index, err)
		}
	}
	return nil
}

func (*lifecycleOperation) ReadyAll(ctx context.Context, runtimes []contracts.Runtime) error {
	for _, runtime := range runtimes {
		if err := runtime.Ready(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (*lifecycleOperation) CloseAll(ctx context.Context, runtimes []contracts.Runtime) error {
	var errs []error
	for index := len(runtimes) - 1; index >= 0; index-- {
		if runtime := runtimes[index]; runtime != nil {
			if err := runtime.Close(ctx); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

func closeRuntimes(ctx context.Context, runtimes []contracts.Runtime, cause error) ([]contracts.Runtime, error) {
	return nil, errors.Join(cause, New().CloseAll(ctx, runtimes))
}
