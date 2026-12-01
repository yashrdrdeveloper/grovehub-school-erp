package impl

import (
	"context"
	"net/http"
	"sync"

	"grovehub/services/audit/internal/app/bootstrap"
	protected "grovehub/services/audit/internal/app/controller/activity/protected"
	"grovehub/services/audit/internal/app/routes"
	"grovehub/services/audit/internal/app/services/monitoring"
)

type runtime struct {
	controller protected.ActivityController
	monitor    monitoring.Monitor
	stop       context.CancelFunc
	wait       sync.WaitGroup
	once       sync.Once
}

var _ bootstrap.Runtime = (*runtime)(nil)

func (module *runtime) RegisterHTTP(mux *http.ServeMux) {
	routes.RegisterHTTP(mux, routes.Controllers{Activity: module.controller})
}

func (module *runtime) Ready() bool {
	return module.monitor.Ready()
}

func (module *runtime) Close() {
	module.once.Do(func() {
		module.monitor.Close()
		module.stop()
		module.wait.Wait()
	})
}
