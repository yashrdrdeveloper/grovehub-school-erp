package impl

import (
	"errors"
	schoolgateway "grovehub/libs/platform/session"
	"log/slog"
	"net/url"

	"gorm.io/gorm"
	"grovehub/services/audit"
	"grovehub/services/identity/client/auditpolicy"
	auditclient "grovehub/services/audit/client/producer"

	foundationclient "grovehub/services/foundation/client/person"
	"grovehub/services/identity/internal/app/bootstrap"
	projectcatalog "grovehub/services/identity/internal/app/repository/projectcatalog/impl"
	projectcatalogcontroller "grovehub/services/identity/internal/app/controller/projectcatalog/restricted/impl"
	configimpl "grovehub/services/identity/internal/app/config/impl"
	securityimpl "grovehub/services/identity/internal/app/services/security/impl"
	integrationclient "grovehub/services/integration/client/connection"
	infrastructure "grovehub/services/infrastructure/client/messaging"
)

type builder struct {
	logger      *slog.Logger
	db          *gorm.DB
	foundation  foundationclient.Client
	integration integrationclient.Client
	events      infrastructure.EventStore
	audit       auditclient.Client
	tenantState schoolgateway.TenantStateLookup
}

var _ bootstrap.Bootstrap = (*builder)(nil)

func New(logger *slog.Logger, db *gorm.DB, foundation foundationclient.Client, integration integrationclient.Client, events infrastructure.EventStore, lookups ...schoolgateway.TenantStateLookup) bootstrap.Bootstrap {
	b := &builder{logger: logger, db: db, foundation: foundation, integration: integration, events: events, audit: audit.NewProducer(events, auditpolicy.Policy())}
	if len(lookups) == 1 { b.tenantState = lookups[0] }
	return b
}

func (b *builder) Build() (bootstrap.Runtime, error) {
	if b.db == nil || b.foundation == nil || b.integration == nil || b.events == nil {
		return nil, errors.New("identity requires PostgreSQL, Foundation, Integration, and Infrastructure")
	}
	if b.logger == nil {
		b.logger = slog.Default()
	}
	settings, err := configimpl.Load()
	if err != nil {
		return nil, err
	}
	if len(settings.EncryptionKey) != 32 {
		return nil, errors.New("identity invitation encryption key must be configured")
	}
	if b.tenantState != nil {
		link, err := url.Parse(settings.SetupURL)
		if err != nil || link.Scheme != "https" || link.Hostname() == "" || link.User != nil || link.Fragment != "" {
			return nil, errors.New("approval execution requires a trusted HTTPS setup URL")
		}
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
