package impl

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"gorm.io/gorm"

	bootstrapconstants "grovehub/launcher/internal/src/bootstrap/constants"
	"grovehub/launcher/internal/src/bootstrap/helpers"
	"grovehub/launcher/internal/src/config"
	"grovehub/launcher/internal/src/services"
	serviceconfigurationconstants "grovehub/launcher/internal/src/services/serviceconfiguration/constants"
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
	databases      map[string]*gorm.DB
}

type serviceWiring struct {
	logger          *slog.Logger
	config          config.Config
	databaseManager *RuntimeDatabaseManager
	modules         serviceModules
	binding         identityBinding
}

// buildServices is the Launcher-owned ordered registry. Every service has the
// same typed Build(ctx, dependencies) contract; this table supplies typed ports
// and exposes only the common Runtime to the iteration mechanism.
func (b *builder) buildServices(ctx context.Context, cleanup *helpers.Cleanup) (serviceModules, []platformbootstrap.Runtime, []services.Configuration, error) {
	databases := make(map[string]*gorm.DB)
	wiring := &serviceWiring{logger: b.logger, config: b.config, modules: serviceModules{databases: databases}}
	wiring.databaseManager = NewRuntimeDatabaseManager(b.dependencies.OpenServiceDatabase, cleanup, databases)
	registrations := []ServiceRegistration{
		{Configuration: services.Configuration{Name: serviceconfigurationconstants.Registry}, Build: wiring.buildRegistry},
		{Configuration: services.Configuration{Name: serviceconfigurationconstants.Infrastructure}, Build: wiring.buildInfrastructure},
		{Configuration: services.Configuration{Name: serviceconfigurationconstants.Foundation, Dependencies: []string{serviceconfigurationconstants.Registry, serviceconfigurationconstants.Infrastructure}}, Build: wiring.buildFoundation},
		{Configuration: services.Configuration{Name: serviceconfigurationconstants.Integration, Dependencies: []string{serviceconfigurationconstants.Infrastructure, serviceconfigurationconstants.Registry}}, DeferredDependencies: []string{serviceconfigurationconstants.Identity}, Build: wiring.buildIntegration},
		{Configuration: services.Configuration{Name: serviceconfigurationconstants.Identity, Dependencies: []string{serviceconfigurationconstants.Foundation, serviceconfigurationconstants.Integration, serviceconfigurationconstants.Infrastructure, serviceconfigurationconstants.Registry}}, Build: wiring.buildIdentity},
		{Configuration: services.Configuration{Name: serviceconfigurationconstants.Audit, Dependencies: []string{serviceconfigurationconstants.Infrastructure, serviceconfigurationconstants.Identity, serviceconfigurationconstants.Registry}}, Build: wiring.buildAudit},
	}
	entries, configurations, err := ValidateRegistrations(registrations)
	if err != nil {
		return serviceModules{}, nil, nil, err
	}

	runtimes, err := platformbootstrap.BuildAll(ctx, entries)
	if len(runtimes) > 0 {
		if registerErr := cleanup.AddContext(func(ctx context.Context) error { return platformbootstrap.CloseAll(ctx, runtimes) }); registerErr != nil {
			return wiring.modules, runtimes, nil, errors.Join(err, registerErr)
		}
	}
	if err != nil {
		return wiring.modules, runtimes, nil, err
	}
	if err := wiring.binding.bind(wiring.modules.identity); err != nil {
		return serviceModules{}, nil, nil, err
	}
	return wiring.modules, runtimes, configurations, nil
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
		Identity:   integrationbootstrap.NewIdentityAccessor(w.binding.resolve),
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
	return w.databaseManager.Open(ctx, service)
}
