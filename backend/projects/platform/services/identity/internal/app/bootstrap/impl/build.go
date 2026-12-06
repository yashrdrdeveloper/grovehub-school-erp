package impl

import (
	"context"
	"log/slog"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	foundationaccessor "grovehub/services/identity/internal/app/accessor/foundation"
	foundationaccessorimpl "grovehub/services/identity/internal/app/accessor/foundation/impl"
	infrastructureaccessor "grovehub/services/identity/internal/app/accessor/infrastructure/impl"
	integrationaccessor "grovehub/services/identity/internal/app/accessor/integration"
	integrationaccessorimpl "grovehub/services/identity/internal/app/accessor/integration/impl"
	"grovehub/services/identity/internal/app/bootstrap"
	"grovehub/services/identity/internal/app/bootstrap/constants"
	"grovehub/services/identity/internal/app/bootstrap/helpers"
	permissionimpl "grovehub/services/identity/internal/app/client/permissions/impl"
	configimpl "grovehub/services/identity/internal/app/config/impl"
	identityaudit "grovehub/services/identity/internal/app/events/producers/audit"
	auditimpl "grovehub/services/identity/internal/app/events/producers/audit/impl"
	"grovehub/services/identity/internal/app/repository/schema"
	securityimpl "grovehub/services/identity/internal/app/services/security/impl"
	infrastructure "grovehub/services/infrastructure/client/messaging"
)

type builder struct {
	logger      *slog.Logger
	db          *gorm.DB
	foundation  foundationaccessor.Accessor
	integration integrationaccessor.Accessor
	events      infrastructure.EventStore
	audit       identityaudit.Producer
	tenantState session.TenantStateLookup
}

var _ bootstrap.Builder = (*builder)(nil)

func New(input bootstrap.Dependencies) bootstrap.Builder {
	return &builder{
		logger:      input.Logger,
		db:          input.DB,
		foundation:  foundationaccessorimpl.New(input.Foundation),
		integration: integrationaccessorimpl.New(input.Integration),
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
	b.audit = auditimpl.New(infrastructureaccessor.NewEventStore(b.events))
	repositories := b.newRepository()
	services, err := b.newServices(repositories, settings)
	if err != nil {
		return nil, err
	}
	controllers := b.newControllers(services)
	module := &runtime{
		logger:           b.logger,
		routes:           controllers,
		projectCatalog:   b.newProjectControllers(repositories),
		client:           b.newClient(controllers.protectedAccount),
		permissions:      permissionimpl.New(services.authorization),
		verifier:         securityimpl.New(repositories.accounts, repositories.sessionAccess, settings.AdminIDs),
		policy:           services.policy,
		db:               b.db,
		tenantState:      b.tenantState,
		invitationWorker: services.worker,
	}
	return module, nil
}
