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

	"grovehub/launcher/internal/src/bootstrap"
	bootstrapconstants "grovehub/launcher/internal/src/bootstrap/constants"
	"grovehub/launcher/internal/src/bootstrap/helpers"
	"grovehub/launcher/internal/src/config"
	launchercontroller "grovehub/launcher/internal/src/controller"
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
		return nil, fmt.Errorf(bootstrapconstants.LoadConfigurationErrorFormat, b.configErr)
	}
	if b.config.RegistryAudience == "" {
		return nil, fmt.Errorf(bootstrapconstants.RegistryAudienceRequired)
	}

	cleanup := &helpers.Cleanup{}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	cleanup.Add(stop)
	defer func() {
		if err != nil {
			cleanup.Close()
		}
	}()

	modules, runtimes, err := b.buildServices(ctx, cleanup)
	if err != nil {
		return nil, err
	}
	capabilities, err := platformbootstrap.CollectCapabilities(runtimes)
	if err != nil {
		return nil, fmt.Errorf(bootstrapconstants.CollectCapabilitiesError, err)
	}
	if err := modules.registry.RegisterCapabilities(ctx, capabilities); err != nil {
		return nil, fmt.Errorf(bootstrapconstants.RegisterCapabilitiesError, err)
	}
	platformRoutes, err := platformbootstrap.CollectRoutes(runtimes)
	if err != nil {
		return nil, fmt.Errorf(bootstrapconstants.CollectRoutesError, err)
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
		return nil, fmt.Errorf(bootstrapconstants.BuildGatewayError, err)
	}

	draining := &atomic.Bool{}
	healthMux := http.NewServeMux()
	routes.RegisterHTTP(healthMux, impl.New(func() bool {
		if draining.Load() {
			return false
		}
		probe, cancel := context.WithTimeout(context.Background(), bootstrapconstants.ReadinessProbeTimeout)
		defer cancel()
		for _, db := range modules.databases {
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
	edge := newEdgeHandler(b.logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && (r.URL.Path == launchercontroller.HealthRoute || r.URL.Path == launchercontroller.ReadyRoute) {
			healthMux.ServeHTTP(w, r)
			return
		}
		gateway.ServeHTTP(w, r)
	}))

	if err := platformbootstrap.StartAll(ctx, runtimes); err != nil {
		return nil, fmt.Errorf(bootstrapconstants.StartServicesError, err)
	}
	return &runtime{ctx: ctx, server: b.dependencies.NewServer(b.config.Address, edge, b.logger, draining), cleanup: cleanup}, nil
}
