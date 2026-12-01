package impl

import (
	"errors"
	"log/slog"

	"gorm.io/gorm"

	"grovehub/libs/platform/session"
	"grovehub/services/audit"
	auditclient "grovehub/services/audit/client/producer"
	foundationclient "grovehub/services/foundation/client/person"
	"grovehub/services/identity/client/auditpolicy"
	"grovehub/services/identity/internal/app/bootstrap"
	"grovehub/services/identity/internal/app/bootstrap/constants"
	"grovehub/services/identity/internal/app/bootstrap/helpers"
	configimpl "grovehub/services/identity/internal/app/config/impl"
	projectcatalogcontroller "grovehub/services/identity/internal/app/controller/projectcatalog/restricted/impl"
	projectcatalog "grovehub/services/identity/internal/app/repository/projectcatalog/impl"
	securityimpl "grovehub/services/identity/internal/app/services/security/impl"
	infrastructure "grovehub/services/infrastructure/client/messaging"
	integrationclient "grovehub/services/integration/client/connection"
)

type builder struct {
	logger      *slog.Logger
	db          *gorm.DB
	foundation  foundationclient.Client
	integration integrationclient.Client
	events      infrastructure.EventStore
	audit       auditclient.Client
	tenantState session.TenantStateLookup
}

var _ bootstrap.Bootstrap = (*builder)(nil)

func New(logger *slog.Logger, db *gorm.DB, foundation foundationclient.Client, integration integrationclient.Client, events infrastructure.EventStore, lookups ...session.TenantStateLookup) bootstrap.Bootstrap {
	b := &builder{
		logger:      logger,
		db:          db,
		foundation:  foundation,
		integration: integration,
		events:      events,
		audit:       audit.NewProducer(events, auditpolicy.Policy()),
	}
	if len(lookups) == 1 {
		b.tenantState = lookups[0]
	}
	return b
}

func (b *builder) Build() (bootstrap.Runtime, error) {
	if b.db == nil || b.foundation == nil || b.integration == nil || b.events == nil {
		return nil, errors.New(constants.DependenciesRequired)
	}
	if b.logger == nil {
		b.logger = slog.Default()
	}
	settings, err := configimpl.Load()
	if err != nil {
		return nil, err
	}
	if err := helpers.ValidateConfig(settings, b.tenantState != nil); err != nil {
		return nil, err
	}
	repositories := b.newRepository()
	services := b.newServices(repositories, settings)
	controllers := b.newControllers(services)
	catalogLifecycle := projectcatalog.NewLifecycle(b.db, b.tenantState)
	module := &runtime{
		logger:   b.logger,
		routes:   controllers,
		projectCatalog: projectcatalogcontroller.New(projectcatalog.New(b.db)),
		projectActivation: projectcatalogcontroller.NewActivation(catalogLifecycle),
		projectEntitlement: projectcatalogcontroller.NewEntitlement(catalogLifecycle),
		projectProvision: projectcatalogcontroller.NewProvision(projectcatalog.NewProvisioner(b.db, b.tenantState)),
		client:   b.newClient(controllers),
		verifier: securityimpl.New(repositories.accounts, repositories.sessions, settings.AdminIDs),
		policy: services.policy,
	}
	module.startWorkers(services.worker)
	return module, nil
}
