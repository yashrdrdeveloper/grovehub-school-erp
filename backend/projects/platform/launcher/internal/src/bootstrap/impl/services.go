package impl

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"grovehub/launcher/internal/src/bootstrap"
	"grovehub/launcher/internal/src/bootstrap/helpers"
	"grovehub/launcher/internal/src/config"
	serviceconfigurationconstants "grovehub/launcher/internal/src/services/serviceConfiguration/constants"
	serviceconfigurationimpl "grovehub/launcher/internal/src/services/serviceConfiguration/impl"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	auditbootstrap "grovehub/services/audit/bootstrap"
	foundationbootstrap "grovehub/services/foundation/bootstrap"
	identitybootstrap "grovehub/services/identity/bootstrap"
	infrastructurebootstrap "grovehub/services/infrastructure/bootstrap"
	messaging "grovehub/services/infrastructure/client/messaging"
	integrationbootstrap "grovehub/services/integration/bootstrap"
	registrybootstrap "grovehub/services/registry/bootstrap"
)

type serviceModules struct {
	registry       registrybootstrap.Runtime
	infrastructure infrastructurebootstrap.Runtime
	foundation     foundationbootstrap.Runtime
	integration    integrationbootstrap.Runtime
	identity       identitybootstrap.Runtime
	audit          auditbootstrap.Runtime
	auditDB        *gorm.DB
}

type serviceWiring struct {
	logger       *slog.Logger
	config       config.Config
	db           *gorm.DB
	dependencies bootstrap.Dependencies
	cleanup      *helpers.Cleanup
	modules      serviceModules
}

// buildServices is the Launcher-owned ordered registry. Every service has the
// same typed Build(ctx, dependencies) contract; this table supplies typed ports
// and exposes only the common Runtime to the iteration mechanism.
func (b *builder) buildServices(ctx context.Context, db *gorm.DB, cleanup *helpers.Cleanup) (serviceModules, []platformbootstrap.Runtime, error) {
	wiring := &serviceWiring{logger: b.logger, config: b.config, db: db, dependencies: b.dependencies, cleanup: cleanup}
	configurations := serviceconfigurationimpl.DefaultConfigurations()
	entries := make([]platformbootstrap.Entry, 0, len(configurations))
	configured := make(map[string]struct{}, len(configurations))
	builders := map[string]func(context.Context) (platformbootstrap.Runtime, error){
		serviceconfigurationconstants.Registry:       wiring.buildRegistry,
		serviceconfigurationconstants.Infrastructure: wiring.buildInfrastructure,
		serviceconfigurationconstants.Foundation:     wiring.buildFoundation,
		serviceconfigurationconstants.Integration:    wiring.buildIntegration,
		serviceconfigurationconstants.Identity:       wiring.buildIdentity,
		serviceconfigurationconstants.Audit:          wiring.buildAudit,
	}
	for _, service := range configurations {
		for _, dependency := range service.Dependencies {
			if _, exists := configured[dependency]; !exists {
				return serviceModules{}, nil, fmt.Errorf("service %s depends on %s, which must be configured first", service.Name, dependency)
			}
		}
		if _, exists := configured[service.Name]; exists {
			return serviceModules{}, nil, fmt.Errorf("duplicate service configuration %s", service.Name)
		}
		build, exists := builders[service.Name]
		if !exists {
			return serviceModules{}, nil, fmt.Errorf("service configuration %s has no typed bootstrap", service.Name)
		}
		configured[service.Name] = struct{}{}
		entries = append(entries, platformbootstrap.Entry{
			Name: service.Name,
			Build: func(ctx context.Context) (platformbootstrap.Runtime, error) {
				return build(ctx)
			},
		})
	}
	if len(configured) != len(builders) {
		return serviceModules{}, nil, fmt.Errorf("service configuration count %d does not match bootstrap count %d", len(configured), len(builders))
	}
	runtimes, err := platformbootstrap.BuildAll(ctx, entries)
	if err != nil {
		return serviceModules{}, nil, err
	}
	cleanup.Add(func() { _ = platformbootstrap.CloseAll(context.Background(), runtimes) })
	return wiring.modules, runtimes, nil
}

func (w *serviceWiring) buildRegistry(ctx context.Context) (platformbootstrap.Runtime, error) {
	module, err := registrybootstrap.New().Build(ctx, registrybootstrap.Dependencies{DB: w.db, Audience: w.config.RegistryAudience})
	if err != nil {
		return nil, fmt.Errorf("initialize Registry: %w", err)
	}
	w.modules.registry = module
	return module, nil
}

func (w *serviceWiring) buildInfrastructure(ctx context.Context) (platformbootstrap.Runtime, error) {
	module, err := infrastructurebootstrap.New().Build(ctx, infrastructurebootstrap.Dependencies{Config: messaging.DefaultMessaging(), DB: w.db, Logger: w.logger})
	if err != nil {
		return nil, fmt.Errorf("initialize Infrastructure: %w", err)
	}
	w.modules.infrastructure = module
	return module, nil
}

func (w *serviceWiring) buildFoundation(ctx context.Context) (platformbootstrap.Runtime, error) {
	module, err := foundationbootstrap.New().Build(ctx, foundationbootstrap.Dependencies{Logger: w.logger, DB: w.db, Events: w.modules.infrastructure.EventStore(), Authorization: w.modules.registry.Authorization()})
	if err != nil {
		return nil, fmt.Errorf("initialize Foundation: %w", err)
	}
	w.modules.foundation = module
	return module, nil
}

func (w *serviceWiring) buildIntegration(ctx context.Context) (platformbootstrap.Runtime, error) {
	module, err := integrationbootstrap.New().Build(ctx, integrationbootstrap.Dependencies{
		Logger: w.logger, DB: w.db, Events: w.modules.infrastructure.MessagingClient(),
		EventStore: w.modules.infrastructure.EventStore(),
		Registry:   integrationbootstrap.NewRegistryAccessor(w.modules.registry.Authorization(), w.modules.registry.TenantStateLookup()),
	})
	if err != nil {
		return nil, fmt.Errorf("initialize Integration: %w", err)
	}
	w.modules.integration = module
	return module, nil
}

func (w *serviceWiring) buildIdentity(ctx context.Context) (platformbootstrap.Runtime, error) {
	module, err := identitybootstrap.New().Build(ctx, identitybootstrap.Dependencies{
		Logger: w.logger, DB: w.db, Foundation: w.modules.foundation.Client(), Integration: w.modules.integration.Client(),
		Events: w.modules.infrastructure.EventStore(), Registry: identitybootstrap.NewRegistryAccessor(w.modules.registry.Authorization(), w.modules.registry.TenantStateLookup()),
	})
	if err != nil {
		return nil, fmt.Errorf("initialize Identity: %w", err)
	}
	w.modules.identity = module
	return module, nil
}

func (w *serviceWiring) buildAudit(ctx context.Context) (platformbootstrap.Runtime, error) {
	auditCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	auditDB, closeAuditDB, err := w.dependencies.OpenAuditDatabase(auditCtx, w.db)
	cancel()
	if err != nil {
		return nil, fmt.Errorf("open Audit database: %w", err)
	}
	w.cleanup.Add(closeAuditDB)
	w.modules.auditDB = auditDB
	module, err := auditbootstrap.New().Build(ctx, auditbootstrap.Dependencies{
		Logger: w.logger, DB: auditDB, Events: w.modules.infrastructure.MessagingClient(),
		Identity: w.modules.identity.PermissionsClient(), Authorization: w.modules.registry.Authorization(),
	})
	if err != nil {
		return nil, fmt.Errorf("initialize Audit: %w", err)
	}
	w.modules.audit = module
	return module, nil
}
