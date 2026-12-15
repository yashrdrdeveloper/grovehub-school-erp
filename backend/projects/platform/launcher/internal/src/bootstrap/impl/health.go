package impl

import (
	"context"
	"net/http"
	"sync/atomic"

	"gorm.io/gorm"

	bootstrapconstants "grovehub/launcher/internal/src/bootstrap/constants"
	controllerimpl "grovehub/launcher/internal/src/controller/impl"
	"grovehub/launcher/internal/src/routes"
	platformbootstrap "grovehub/libs/platform/bootstrap"
)

func NewHealthHandler(databases map[string]*gorm.DB, runtimes []platformbootstrap.Runtime, draining, started *atomic.Bool) http.Handler {
	healthMux := http.NewServeMux()
	routes.RegisterHTTP(healthMux, controllerimpl.New(func() bool {
		if draining.Load() || !started.Load() {
			return false
		}
		probe, cancel := context.WithTimeout(context.Background(), bootstrapconstants.ReadinessProbeTimeout)
		defer cancel()
		for _, db := range databases {
			sqlDB, err := db.DB()
			if err != nil || sqlDB.PingContext(probe) != nil {
				return false
			}
		}
		if platformbootstrap.ReadyAll(probe, runtimes) != nil {
			return false
		}
		return !draining.Load()
	}))
	routes.RegisterFallback(healthMux)
	return healthMux
}
