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
	"grovehub/launcher/internal/src/services/gateway/operations/owned"
	tenantaccess "grovehub/launcher/internal/src/services/gateway/operations/tenant/access"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	"grovehub/services/registry"
	"grovehub/services/audit"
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

// NewWithDependencies composes the launcher with explicitly supplied runtime
// adapters. Production uses DefaultDependencies; callers own alternate adapters.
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

	cleanup := &helpers.Cleanup{}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	cleanup.Add(stop)
	defer func() {
		if err != nil {
			cleanup.Close()
		}
	}()

	var tenantState session.TenantStateLookup
	var tenantCheck session.TenantCheck
	if b.config.SessionProjectID == "" {
		tenantState, tenantCheck, err = b.newTenantState()
		if err != nil {
			return nil, err
		}
	} else {
		// A Registry-bound deployment must not fall back to a legacy
		// project-specific endpoint when Registry is unavailable.
		if b.config.RegistryAudience == "" || utils.ValidateUUID(b.config.SessionProjectID) != nil ||
			b.config.TenantOrigin != "" || b.config.TenantKeyID != "" || b.config.TenantPrivateKey != "" {
			return nil, fmt.Errorf("invalid or conflicting Registry session configuration")
		}
	}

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

	cleanup.Add(func() {
		_ = sqlDB.Close()
	})

	var registryRuntime registry.Module
	if b.config.RegistryAudience != "" {
		registryRuntime, err = registry.Bootstrap().Build(registry.Dependencies{
			DB: db, Audience: b.config.RegistryAudience,
		})
		if err != nil {
			return nil, fmt.Errorf("initialize Registry: %w", err)
		}
	}
	if b.config.SessionProjectID != "" {
		tenantState, err = tenantaccess.NewRegistryTenantState(b.config.SessionProjectID, registryRuntime.Authorization())
		if err != nil {
			return nil, fmt.Errorf("initialize Registry tenant state: %w", err)
		}
		tenantCheck = session.ActiveTenantCheck(tenantState)
	}

	modules, err := b.newServices(ctx, db, tenantState, cleanup)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	ownedRoutes := http.NewServeMux()
	if registryRuntime != nil {
		registryRuntime.RegisterHTTP(mux)
		registryRuntime.RegisterHTTP(ownedRoutes)
		for _, targetMux := range []*http.ServeMux{mux, ownedRoutes} {
			if err := audit.RegisterScopedReceipts(targetMux, modules.auditDB, registryRuntime.Authorization()); err != nil {
				return nil, fmt.Errorf("initialize scoped Audit receipts: %w", err)
			}
		}
	}
	draining := &atomic.Bool{}
	if err := registerRoutes(mux, db, sqlDB, modules, draining); err != nil {
		return nil, err
	}

	b.startWorkers(ctx, db, tenantState, cleanup)
	gateway, err := b.newGateway(mux, modules, tenantCheck)
	if err != nil {
		return nil, err
	}

	handler := newEdgeHandler(b.logger, mux, owned.New(mux, ownedRoutes, gateway.External()))
	return &runtime{ctx: ctx, server: b.dependencies.NewServer(b.config.Address, handler, b.logger, draining), cleanup: cleanup}, nil
}
