package impl

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"sync/atomic"

	"gorm.io/gorm"
	"grovehub/launcher/internal/src/bootstrap"
	bootstrapconstants "grovehub/launcher/internal/src/bootstrap/constants"
	"grovehub/launcher/internal/src/bootstrap/helpers"
	"grovehub/launcher/internal/src/config"
	databaseconfig "grovehub/launcher/internal/src/config/database"
	"grovehub/launcher/internal/src/server"
	serviceconfigurationconstants "grovehub/launcher/internal/src/services/serviceconfiguration/constants"
	platformbootstrap "grovehub/libs/platform/bootstrap"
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
	dependencies := DefaultDependencies()
	serviceNames := []string{serviceconfigurationconstants.Registry, serviceconfigurationconstants.Infrastructure, serviceconfigurationconstants.Foundation, serviceconfigurationconstants.Integration, serviceconfigurationconstants.Identity, serviceconfigurationconstants.Audit}
	settings, databaseErr := databaseconfig.RuntimeSetFromEnv(serviceNames)
	if databaseErr == nil {
		dependencies.OpenServiceDatabase = func(ctx context.Context, service string) (*gorm.DB, error) {
			return NewServicePostgresDBWithSettings(ctx, settings[service])
		}
	}
	b := newBuilder(logger, configuration, dependencies)
	b.configErr = errors.Join(err, databaseErr)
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

func (b *builder) Build(ctx context.Context) (result bootstrap.Runtime, err error) {
	if b.configErr != nil {
		return nil, fmt.Errorf(bootstrapconstants.LoadConfigurationErrorFormat, b.configErr)
	}
	if strings.TrimSpace(b.config.RegistryAudience) == "" || strings.TrimSpace(b.config.RegistryAudience) != b.config.RegistryAudience {
		return nil, fmt.Errorf(bootstrapconstants.RegistryAudienceRequired)
	}

	cleanup := &helpers.Cleanup{}
	if ctx == nil {
		return nil, context.Canceled
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			err = CleanupAfterBuildFailure(cleanup, err, bootstrapconstants.ApplicationShutdownTimeout)
		}
	}()

	modules, runtimes, configurations, err := b.buildServices(ctx, cleanup)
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
	grpcServer, hasGRPCServices, err := newGRPCServer(b.config, runtimes)
	if err != nil {
		return nil, err
	}
	draining := &atomic.Bool{}
	started := &atomic.Bool{}
	gateway, err := composeGateway(b.config, modules, platformRoutes, configurations)
	if err != nil {
		return nil, err
	}
	health := NewHealthHandler(modules.databases, runtimes, draining, started)
	edge := NewApplicationHandler(b.logger, gateway, health, draining, started)

	if b.dependencies.NewServer == nil {
		return nil, errors.New("server factory required")
	}
	var transport server.Server
	if hasGRPCServices {
		if b.dependencies.NewGRPCServer == nil {
			grpcServer.Stop()
			return nil, errors.New("gRPC server factory required")
		}
		transport = b.dependencies.NewGRPCServer(b.config.Address, b.config.GRPCAddress, edge, grpcServer, b.logger, draining)
	} else {
		transport = b.dependencies.NewServer(b.config.Address, edge, b.logger, draining)
	}
	if transport == nil {
		return nil, errors.New("server required")
	}
	return NewRuntime(transport, cleanup, runtimes, draining, started), nil
}
