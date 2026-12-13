package impl

import (
	"context"
	"errors"
	errorconstants "grovehub/services/identity/internal/app/constants/error"
	"log/slog"

	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
	foundationclient "grovehub/services/foundation/client/person"
	foundationaccessor "grovehub/services/identity/internal/app/accessor/foundation"
	foundationaccessorimpl "grovehub/services/identity/internal/app/accessor/foundation/impl"
	infrastructureaccessor "grovehub/services/identity/internal/app/accessor/infrastructure/impl"
	integrationaccessor "grovehub/services/identity/internal/app/accessor/integration"
	integrationaccessorimpl "grovehub/services/identity/internal/app/accessor/integration/impl"
	registryaccessor "grovehub/services/identity/internal/app/accessor/registry"
	"grovehub/services/identity/internal/app/bootstrap"
	"grovehub/services/identity/internal/app/bootstrap/constants"
	"grovehub/services/identity/internal/app/bootstrap/helpers"
	"grovehub/services/identity/internal/app/bootstrap/readiness"
	permissionimpl "grovehub/services/identity/internal/app/client/permissions/impl"
	configimpl "grovehub/services/identity/internal/app/config/impl"
	identityaudit "grovehub/services/identity/internal/app/events/producers/audit"
	auditimpl "grovehub/services/identity/internal/app/events/producers/audit/impl"
	projectauditimpl "grovehub/services/identity/internal/app/events/producers/audit/operations/project/impl"
	recordauditimpl "grovehub/services/identity/internal/app/events/producers/audit/operations/record/impl"
	securityimpl "grovehub/services/identity/internal/app/services/security/impl"
	infrastructure "grovehub/services/infrastructure/client/messaging"
)

type builder struct {
	logger           *slog.Logger
	db               *gorm.DB
	foundation       foundationaccessor.Accessor
	foundationClient foundationclient.Client
	integration      integrationaccessor.Accessor
	events           infrastructure.EventStore
	audit            identityaudit.Producer
	tenantState      session.TenantStateLookup
	registry         registryaccessor.Accessor
}

var _ bootstrap.Builder = (*builder)(nil)

func New(input bootstrap.Dependencies) bootstrap.Builder {
	var tenantState session.TenantStateLookup
	if input.Registry != nil {
		tenantState = input.Registry.TenantState()
	}
	return &builder{
		logger:           input.Logger,
		db:               input.DB,
		foundation:       foundationaccessorimpl.New(input.Foundation),
		foundationClient: input.Foundation,
		integration:      integrationaccessorimpl.New(input.Integration),
		events:           input.Events,
		tenantState:      tenantState,
		registry:         input.Registry,
	}
}

func (b *builder) Build() (bootstrap.Runtime, error) {
	if b.registry == nil || b.registry.Authorization() == nil || b.registry.TenantState() == nil {
		return nil, errors.New(errorconstants.IdentityBootstrapRequiresRegistryAuthorizationAndTenantStateMessage)
	}
	if err := helpers.ValidateDependencies(b.db, b.foundationClient, b.integration, b.events, b.tenantState); err != nil {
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
	if err := readiness.Check(ctx, b.db); err != nil {
		return nil, err
	}
	auditStore := infrastructureaccessor.NewEventStore(b.events)
	b.audit = auditimpl.New(recordauditimpl.New(auditStore), projectauditimpl.New(auditStore))
	repositories := b.newRepository()
	services, err := b.newServices(repositories, settings)
	if err != nil {
		return nil, err
	}
	controllers := b.newControllers(services)
	permissionClient := permissionimpl.New(services.authorization, services.registry)
	module := &runtime{
		logger:           b.logger,
		routes:           controllers,
		projectCatalog:   b.newProjectControllers(repositories),
		client:           b.newClient(controllers.protectedAccount),
		permissions:      permissionClient,
		registrar:        permissionClient,
		verifier:         securityimpl.New(repositories.accounts, repositories.sessionAccess, settings.AdminIDs),
		policy:           services.policy,
		db:               b.db,
		tenantState:      b.tenantState,
		registry:         b.registry.Authorization(),
		invitationWorker: services.worker,
	}
	return module, nil
}
