package impl

import (
	"context"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/audit/internal/app/bootstrap"
	"grovehub/services/audit/internal/app/routes"
	"grovehub/services/audit/internal/app/services/monitoring"
	"grovehub/services/audit/internal/app/services/security"
)

type runtime struct {
	routeVerifier    security.RouteVerifier
	controllers      routes.Controllers
	monitor          monitoring.Monitor
	workers          []func(context.Context)
	workersLifecycle platformbootstrap.Workers
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (module *runtime) Start(startup, workers context.Context) error {
	if err := startup.Err(); err != nil {
		return err
	}
	return module.workersLifecycle.Start(workers, module.workers...)
}

func (module *runtime) Ready(ctx context.Context) error {
	if ctx == nil {
		return platformbootstrap.ErrContextRequired
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := module.workersLifecycle.Ready(ctx, len(module.workers) > 0); err != nil {
		return err
	}
	if !module.monitor.Ready() {
		return context.DeadlineExceeded
	}
	return nil
}

func (module *runtime) Close(ctx context.Context) error {
	return module.workersLifecycle.Close(ctx, func() error { module.monitor.Close(); return nil })
}
