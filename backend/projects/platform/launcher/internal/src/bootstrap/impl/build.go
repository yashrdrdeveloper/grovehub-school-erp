package impl

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"grovehub/launcher/internal/src/bootstrap"
	"grovehub/launcher/internal/src/bootstrap/helpers"
	"grovehub/launcher/internal/src/config"
	"grovehub/launcher/internal/src/controller/impl"
	"grovehub/launcher/internal/src/routes"
	serviceconfigurationimpl "grovehub/launcher/internal/src/services/serviceConfiguration/impl"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	platformgateway "grovehub/libs/platform/gateway"
)

type builder struct {
	logger       *slog.Logger
	config       config.Config
	configErr    error
	dependencies bootstrap.Dependencies
}

var _ bootstrap.Bootstrap = (*builder)(nil)

func New(logger *slog.Logger) bootstrap.Bootstrap {
	configuration, err := config.FromEnv()
	b := newBuilder(logger, configuration, DefaultDependencies())
	b.configErr = err
	return b
}

func NewWithDependencies(logger *slog.Logger, configuration config.Config, dependencies bootstrap.Dependencies) bootstrap.Bootstrap {
	return newBuilder(logger, configuration, dependencies)
}

func newBuilder(logger *slog.Logger, configuration config.Config, dependencies bootstrap.Dependencies) *builder {
	if logger == nil {
		logger = slog.Default()
	}
	return &builder{logger: logger, config: configuration, dependencies: dependencies}
}

func (b *builder) Build() (result bootstrap.Runtime, err error) {
	if b.configErr != nil {
		return nil, fmt.Errorf("load launcher configuration: %w", b.configErr)
	}
	if b.config.RegistryAudience == "" {
		return nil, fmt.Errorf("Registry audience required")
	}

	cleanup := &helpers.Cleanup{}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	cleanup.Add(stop)
	defer func() {
		if err != nil {
			cleanup.Close()
		}
	}()

	databaseCtx, cancelDatabase := context.WithTimeout(ctx, 5*time.Second)
	db, err := b.dependencies.OpenDatabase(databaseCtx)
	cancelDatabase()
	if err != nil {
		return nil, fmt.Errorf("bootstrap PostgreSQL: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("access PostgreSQL connection: %w", err)
	}
	cleanup.Add(func() { _ = sqlDB.Close() })

	modules, runtimes, err := b.buildServices(ctx, db, cleanup)
	if err != nil {
		return nil, err
	}
	capabilities, err := platformbootstrap.CollectCapabilities(runtimes)
	if err != nil {
		return nil, fmt.Errorf("collect provider capabilities: %w", err)
	}
	if err := modules.registry.RegisterCapabilities(ctx, capabilities); err != nil {
		return nil, fmt.Errorf("register provider capabilities: %w", err)
	}
	platformRoutes, err := platformbootstrap.CollectRoutes(runtimes)
	if err != nil {
		return nil, fmt.Errorf("collect service routes: %w", err)
	}
	configurationService := serviceconfigurationimpl.New(serviceconfigurationimpl.DefaultConfigurations(), modules.registry.Authorization())
	configurationRoutes := configurationService.Routes()
	for index := range configurationRoutes {
		if configurationRoutes[index].Policy.RequireWorkload {
			configurationRoutes[index].WorkloadVerifier = func(ctx context.Context, request *http.Request, _ platformbootstrap.RoutePolicy) (context.Context, error) {
				return configurationService.VerifyWorkload(ctx, request)
			}
		}
	}
	platformRoutes = append(platformRoutes, configurationRoutes...)
	gateway, err := platformgateway.New(platformgateway.Config{
		Routes: platformRoutes, Sessions: modules.identity, Authorize: modules.identity,
		Origin: b.config.AllowedOrigin,
	})
	if err != nil {
		return nil, fmt.Errorf("build Gateway: %w", err)
	}

	auditSQL, err := modules.auditDB.DB()
	if err != nil {
		return nil, fmt.Errorf("access Audit database connection: %w", err)
	}
	draining := &atomic.Bool{}
	healthMux := http.NewServeMux()
	routes.RegisterHTTP(healthMux, impl.New(func() bool {
		if draining.Load() {
			return false
		}
		probe, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if sqlDB.PingContext(probe) != nil || auditSQL.PingContext(probe) != nil || platformbootstrap.ReadyAll(probe, runtimes) != nil {
			return false
		}
		return !draining.Load()
	}))
	routes.RegisterFallback(healthMux)
	edge := newEdgeHandler(b.logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && (r.URL.Path == "/health" || r.URL.Path == "/ready") {
			healthMux.ServeHTTP(w, r)
			return
		}
		gateway.ServeHTTP(w, r)
	}))

	if err := platformbootstrap.StartAll(ctx, runtimes); err != nil {
		return nil, fmt.Errorf("start service runtimes: %w", err)
	}
	return &runtime{ctx: ctx, server: b.dependencies.NewServer(b.config.Address, edge, b.logger, draining), cleanup: cleanup}, nil
}
