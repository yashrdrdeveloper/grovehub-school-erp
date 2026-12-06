package impl

import (
	"context"
	"sync"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/audit/internal/app/bootstrap"
	"grovehub/services/audit/internal/app/routes"
	"grovehub/services/audit/internal/app/services/monitoring"
)

type runtime struct {
	controllers routes.Controllers
	monitor     monitoring.Monitor
	workers     []worker
	stop        context.CancelFunc
	wait        sync.WaitGroup
	once        sync.Once
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (module *runtime) Routes() platformbootstrap.Routes {
	return routes.PlatformRoutes(module.controllers)
}

func (module *runtime) Start(ctx context.Context) error {
	module.startWorkers(ctx, module.workers...)
	return nil
}

func (module *runtime) Ready(context.Context) error {
	if !module.monitor.Ready() {
		return context.DeadlineExceeded
	}
	return nil
}

func (module *runtime) Close(context.Context) error {
	module.once.Do(func() {
		module.monitor.Close()
		if module.stop != nil {
			module.stop()
		}
		module.wait.Wait()
	})
	return nil
}
