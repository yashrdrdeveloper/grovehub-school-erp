package impl

import (
	"context"
	"log/slog"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	"grovehub/services/audit"
	auditclient "grovehub/services/audit/client/producer"
	foundationclient "grovehub/services/foundation/client/person"
	"grovehub/services/identity/internal/app/bootstrap"
	"grovehub/services/identity/internal/app/bootstrap/constants"
	"grovehub/services/identity/internal/app/bootstrap/helpers"
	configimpl "grovehub/services/identity/internal/app/config/impl"
	"grovehub/services/identity/internal/app/events/auditpolicy"
	"grovehub/services/identity/internal/app/repository/schema"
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

func New(input bootstrap.Dependencies) bootstrap.Bootstrap {
	return &builder{
		logger:      input.Logger,
		db:          input.DB,
		foundation:  input.Foundation,
		integration: input.Integration,
		events:      input.Events,
		tenantState: input.TenantState,
	}
}

func (b *builder) Build() (bootstrap.Runtime, error) {
	if err := helpers.ValidateDependencies(b.db, b.foundation, b.integration, b.events, b.tenantState); err != nil {
		return nil, err
	}
	if utils.IsNull(b.logger) {
		b.logger = slog.Default()
	}
	settings, err := configimpl.Load()
	if err != nil {
		return nil, err
	}
	if err := helpers.ValidateConfig(settings); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), constants.SchemaCheckTimeout)
	defer cancel()
	if err := schema.Check(ctx, b.db); err != nil {
		return nil, err
	}
	b.audit = audit.NewProducer(b.events, auditpolicy.Policy())
	repositories := b.newRepository()
	services, err := b.newServices(repositories, settings)
	if err != nil {
		return nil, err
	}
	controllers := b.newControllers(services)
	module := &runtime{
		logger:         b.logger,
		routes:         controllers,
		projectCatalog: b.newProjectControllers(repositories),
		client:         b.newClient(controllers.protectedAccount),
		verifier:       securityimpl.New(repositories.accounts, repositories.sessionAccess, settings.AdminIDs),
		policy:         services.policy,
	}
	module.startWorkers(services.worker)
	return module, nil
}
