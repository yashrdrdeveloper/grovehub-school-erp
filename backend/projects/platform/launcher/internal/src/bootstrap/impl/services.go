package impl

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"grovehub/launcher/internal/src/bootstrap"
	bootstrapconstants "grovehub/launcher/internal/src/bootstrap/constants"
	"grovehub/launcher/internal/src/bootstrap/helpers"
	"grovehub/launcher/internal/src/config"
	serviceconfigurationconstants "grovehub/launcher/internal/src/services/serviceConfiguration/constants"
	serviceconfigurationimpl "grovehub/launcher/internal/src/services/serviceConfiguration/impl"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	platformsession "grovehub/libs/platform/session"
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
	databases      map[string]*gorm.DB
}

type postgresIdentity struct {
	Database  string
	Address   string
	Port      int
	StartedAt time.Time
}

type serviceWiring struct {
	logger       *slog.Logger
	config       config.Config
	dependencies bootstrap.Dependencies
	cleanup      *helpers.Cleanup
	modules      serviceModules
}

// buildServices is the Launcher-owned ordered registry. Every service has the
// same typed Build(ctx, dependencies) contract; this table supplies typed ports
// and exposes only the common Runtime to the iteration mechanism.
func (b *builder) buildServices(ctx context.Context, cleanup *helpers.Cleanup) (serviceModules, []platformbootstrap.Runtime, error) {
	wiring := &serviceWiring{logger: b.logger, config: b.config, dependencies: b.dependencies, cleanup: cleanup, modules: serviceModules{databases: make(map[string]*gorm.DB)}}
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
				return serviceModules{}, nil, fmt.Errorf(bootstrapconstants.ServiceDependencyOrderError, service.Name, dependency)
			}
		}
		if _, exists := configured[service.Name]; exists {
			return serviceModules{}, nil, fmt.Errorf(bootstrapconstants.DuplicateServiceConfigurationError, service.Name)
		}
		build, exists := builders[service.Name]
		if !exists {
			return serviceModules{}, nil, fmt.Errorf(bootstrapconstants.MissingTypedServiceBootstrapError, service.Name)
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
		return serviceModules{}, nil, fmt.Errorf(bootstrapconstants.ServiceConfigurationCountError, len(configured), len(builders))
	}
	runtimes, err := platformbootstrap.BuildAll(ctx, entries)
	if err != nil {
		return serviceModules{}, nil, err
	}
	cleanup.Add(func() { _ = platformbootstrap.CloseAll(context.Background(), runtimes) })
	return wiring.modules, runtimes, nil
}

func (w *serviceWiring) buildRegistry(ctx context.Context) (platformbootstrap.Runtime, error) {
	db, err := w.database(ctx, serviceconfigurationconstants.Registry)
	if err != nil {
		return nil, err
	}
	module, err := registrybootstrap.New().Build(ctx, registrybootstrap.Dependencies{DB: db, Audience: w.config.RegistryAudience})
	if err != nil {
		return nil, fmt.Errorf(bootstrapconstants.InitializeRegistryError, err)
	}
	w.modules.registry = module
	return module, nil
}

func (w *serviceWiring) buildInfrastructure(ctx context.Context) (platformbootstrap.Runtime, error) {
	db, err := w.database(ctx, serviceconfigurationconstants.Infrastructure)
	if err != nil {
		return nil, err
	}
	module, err := infrastructurebootstrap.New().Build(ctx, infrastructurebootstrap.Dependencies{Config: messaging.DefaultMessaging(), DB: db, Logger: w.logger})
	if err != nil {
		return nil, fmt.Errorf(bootstrapconstants.InitializeInfrastructureError, err)
	}
	w.modules.infrastructure = module
	return module, nil
}

func (w *serviceWiring) buildFoundation(ctx context.Context) (platformbootstrap.Runtime, error) {
	db, err := w.database(ctx, serviceconfigurationconstants.Foundation)
	if err != nil {
		return nil, err
	}
	module, err := foundationbootstrap.New().Build(ctx, foundationbootstrap.Dependencies{Logger: w.logger, DB: db, Events: w.modules.infrastructure.EventStore(), Authorization: w.modules.registry.Authorization()})
	if err != nil {
		return nil, fmt.Errorf(bootstrapconstants.InitializeFoundationError, err)
	}
	w.modules.foundation = module
	return module, nil
}

func (w *serviceWiring) buildIntegration(ctx context.Context) (platformbootstrap.Runtime, error) {
	db, err := w.database(ctx, serviceconfigurationconstants.Integration)
	if err != nil {
		return nil, err
	}
	module, err := integrationbootstrap.New().Build(ctx, integrationbootstrap.Dependencies{
		Logger: w.logger, DB: db, Events: w.modules.infrastructure.MessagingClient(),
		EventStore: w.modules.infrastructure.EventStore(),
		Registry:   integrationbootstrap.NewRegistryAccessor(w.modules.registry.Authorization(), w.modules.registry.TenantStateLookup()),
		Identity: integrationbootstrap.NewIdentityAccessor(func() platformsession.AccessVerifier {
			// Identity builds after Integration; routes invoke this resolver only
			// after BuildAll has constructed every service runtime.
			return w.modules.identity
		}),
	})
	if err != nil {
		return nil, fmt.Errorf(bootstrapconstants.InitializeIntegrationError, err)
	}
	w.modules.integration = module
	return module, nil
}

func (w *serviceWiring) buildIdentity(ctx context.Context) (platformbootstrap.Runtime, error) {
	db, err := w.database(ctx, serviceconfigurationconstants.Identity)
	if err != nil {
		return nil, err
	}
	module, err := identitybootstrap.New().Build(ctx, identitybootstrap.Dependencies{
		Logger: w.logger, DB: db, Foundation: w.modules.foundation.Client(), Integration: w.modules.integration.Client(),
		Events: w.modules.infrastructure.EventStore(), Registry: identitybootstrap.NewRegistryAccessor(w.modules.registry.Authorization(), w.modules.registry.TenantStateLookup()),
	})
	if err != nil {
		return nil, fmt.Errorf(bootstrapconstants.InitializeIdentityError, err)
	}
	w.modules.identity = module
	return module, nil
}

func (w *serviceWiring) buildAudit(ctx context.Context) (platformbootstrap.Runtime, error) {
	auditDB, err := w.database(ctx, serviceconfigurationconstants.Audit)
	if err != nil {
		return nil, err
	}
	module, err := auditbootstrap.New().Build(ctx, auditbootstrap.Dependencies{
		Logger: w.logger, DB: auditDB, Events: w.modules.infrastructure.MessagingClient(),
		Identity: w.modules.identity.PermissionsClient(), PermissionRegistrar: w.modules.identity.PermissionsRegistrar(),
		IdentityVerifier: w.modules.identity, Authorization: w.modules.registry.Authorization(),
	})
	if err != nil {
		return nil, fmt.Errorf(bootstrapconstants.InitializeAuditError, err)
	}
	w.modules.audit = module
	return module, nil
}

func (w *serviceWiring) database(ctx context.Context, service string) (*gorm.DB, error) {
	if db := w.modules.databases[service]; db != nil {
		return db, nil
	}
	if w.dependencies.OpenServiceDatabase == nil {
		return nil, fmt.Errorf(bootstrapconstants.DatabaseOpenerUnavailable, service)
	}
	databaseCtx, cancel := context.WithTimeout(ctx, bootstrapconstants.ServiceDatabaseTimeout)
	defer cancel()
	db, err := w.dependencies.OpenServiceDatabase(databaseCtx, service)
	if err != nil {
		return nil, fmt.Errorf(bootstrapconstants.OpenServiceDatabaseError, service, err)
	}
	if db == nil {
		return nil, fmt.Errorf(bootstrapconstants.NilServiceDatabaseError, service)
	}
	raw, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf(bootstrapconstants.AccessServicePoolError, service, err)
	}
	w.cleanup.Add(func() { _ = raw.Close() })
	var identity postgresIdentity
	if err := db.Raw(bootstrapconstants.DatabaseIdentityQuery).Scan(&identity).Error; err != nil {
		return nil, fmt.Errorf(bootstrapconstants.IdentifyRuntimeDatabaseError, service, err)
	}
	for existingName, existingDB := range w.modules.databases {
		var existing postgresIdentity
		if err := existingDB.Raw(bootstrapconstants.DatabaseIdentityQuery).Scan(&existing).Error; err != nil {
			return nil, fmt.Errorf(bootstrapconstants.IdentifyRuntimeDatabaseError, existingName, err)
		}
		if identity != existing {
			return nil, fmt.Errorf(bootstrapconstants.DatabaseIdentityMismatch, existingName, service)
		}
	}
	w.modules.databases[service] = db
	return db, nil
}
