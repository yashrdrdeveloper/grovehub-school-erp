package impl

import (
	"context"
	"errors"
	"fmt"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/bootstrap/internal/src/contracts"
	routehelpers "grovehub/libs/platform/bootstrap/internal/src/helpers/routes"
	"grovehub/libs/platform/bootstrap/internal/src/operations/lifecycle"
)

type lifecycleOperation struct{}

var _ lifecycle.Operation = (*lifecycleOperation)(nil)

func New() lifecycle.Operation { return &lifecycleOperation{} }

func (*lifecycleOperation) BuildAll(ctx context.Context, entries []contracts.Entry) ([]contracts.Runtime, error) {
	if ctx == nil {
		return nil, errors.New("construction context required")
	}
	seen := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		if entry.Name == "" || entry.Build == nil {
			return nil, errors.New("service bootstrap entry is incomplete")
		}
		if _, ok := seen[entry.Name]; ok {
			return nil, fmt.Errorf("%w: %s", contracts.ErrDuplicateService, entry.Name)
		}
		seen[entry.Name] = struct{}{}
	}
	runtimes := make([]contracts.Runtime, 0, len(entries))
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return runtimes, err
		}
		runtime, err := entry.Build(ctx)
		// A non-nil runtime transfers ownership even when Build also returns an error.
		if !utils.IsNull(runtime) {
			runtimes = append(runtimes, runtime)
		}
		if err != nil {
			return runtimes, fmt.Errorf("build %s: %w", entry.Name, err)
		}
		if utils.IsNull(runtime) {
			return runtimes, fmt.Errorf("build %s: nil runtime", entry.Name)
		}
	}
	if err := ctx.Err(); err != nil {
		return runtimes, err
	}
	return runtimes, nil
}

func (*lifecycleOperation) CollectRoutes(runtimes []contracts.Runtime) (contracts.Routes, error) {
	var routes contracts.Routes
	for _, runtime := range runtimes {
		if utils.IsNull(runtime) {
			return nil, errors.New("nil service runtime")
		}
		routes = append(routes, runtime.Routes()...)
	}
	if err := routehelpers.Validate(routes); err != nil {
		return nil, err
	}
	return routes, nil
}

// StartAll leaves rollback to the application owner, which also owns pools and HTTP resources.
func (*lifecycleOperation) StartAll(startup, workers context.Context, runtimes []contracts.Runtime) error {
	if startup == nil || workers == nil {
		return errors.New("startup and worker contexts required")
	}
	for i, r := range runtimes {
		if err := startup.Err(); err != nil {
			return err
		}
		if utils.IsNull(r) {
			return fmt.Errorf("start service runtime %d: nil runtime", i)
		}
		if err := r.Start(startup, workers); err != nil {
			return fmt.Errorf("start service runtime %d: %w", i, err)
		}
	}
	return startup.Err()
}

func (*lifecycleOperation) ReadyAll(ctx context.Context, runtimes []contracts.Runtime) error {
	if ctx == nil {
		return errors.New("readiness context required")
	}
	for i, r := range runtimes {
		if err := ctx.Err(); err != nil {
			return err
		}
		if utils.IsNull(r) {
			return fmt.Errorf("ready service runtime %d: nil runtime", i)
		}
		if err := r.Ready(ctx); err != nil {
			return fmt.Errorf("ready service runtime %d: %w", i, err)
		}
	}
	return ctx.Err()
}

func (*lifecycleOperation) CloseAll(ctx context.Context, runtimes []contracts.Runtime) error {
	if ctx == nil {
		return errors.New("shutdown context required")
	}
	for i := len(runtimes) - 1; i >= 0; i-- {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("shutdown before closing service runtime %d: %w", i, err)
		}
		if r := runtimes[i]; !utils.IsNull(r) {
			if err := r.Close(ctx); err != nil {
				return fmt.Errorf("close service runtime %d: %w", i, err)
			}
			if err := ctx.Err(); err != nil {
				return fmt.Errorf("shutdown after closing service runtime %d: %w", i, err)
			}
		}
	}
	return ctx.Err()
}
