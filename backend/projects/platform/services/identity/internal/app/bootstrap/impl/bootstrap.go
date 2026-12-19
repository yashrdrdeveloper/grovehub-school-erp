package impl

import (
	"context"
	"errors"
	platformbootstrap "grovehub/libs/platform/bootstrap"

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

	permissionimpl "grovehub/services/identity/internal/app/client/permissions/impl"
	configimpl "grovehub/services/identity/internal/app/config/impl"
	identityaudit "grovehub/services/identity/internal/app/events/producers/audit"
	auditimpl "grovehub/services/identity/internal/app/events/producers/audit/impl"
	projectauditimpl "grovehub/services/identity/internal/app/events/producers/audit/operations/project/impl"
	recordauditimpl "grovehub/services/identity/internal/app/events/producers/audit/operations/record/impl"
	securityimpl "grovehub/services/identity/internal/app/services/security/impl"
	infrastructure "grovehub/services/infrastructure/client/messaging"
)

type composition struct {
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

func Build(ctx context.Context, input bootstrap.Dependencies) (bootstrap.Runtime, error) {
	var tenantState session.TenantStateLookup
	if input.Registry != nil {
		tenantState = input.Registry.TenantState()
	}
	b := &composition{
		logger: input.Logger, db: input.DB,
		foundation: foundationaccessorimpl.New(input.Foundation), foundationClient: input.Foundation,
		integration: integrationaccessorimpl.New(input.Integration), events: input.Events,
		tenantState: tenantState, registry: input.Registry,
	}
	if ctx == nil {
		return nil, context.Canceled
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if b.registry == nil || b.registry.Authorization() == nil || b.registry.TenantState() == nil {
		return nil, errors.New(errorconstants.IdentityBootstrapRequiresRegistryAuthorizationAndTenantStateMessage)
	}
	if err := helpers.ValidateDependencies(b.db, b.foundationClient, b.integration, b.events, b.tenantState); err != nil {
		return nil, err
	}
	if utils.IsNull(b.logger) {
		b.logger = slog.Default()
	}
	settings, err := configimpl.LoadValidated()
	if err != nil {
		return nil, err
	}
	schemaCtx, cancel := context.WithTimeout(ctx, constants.SchemaCheckTimeout)
	defer cancel()
	if err := checkSchema(schemaCtx, b.db); err != nil {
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
		routes:         controllers,
		projectCatalog: b.newProjectControllers(repositories),
		client:         b.newClient(controllers.protectedAccount),
		permissions:    permissionClient,
		registrar:      permissionClient,
		verifier:       securityimpl.New(repositories.accounts, repositories.memberships, b.tenantState, repositories.sessionAccess, settings.AdminIDs),
		policy:         services.policy,
		workers:        []func(context.Context){newInvitationTask(services.worker, b.logger)},
	}
	module.workers = append(module.workers, b.newReconciliationTask())
	module.routeVerifier = securityimpl.NewRouteVerifier(b.registry.Authorization(), module.verifier, module.policy)
	return module, nil
}

// NewBootstrap returns the service's typed construction contract.
func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{BuildRuntime: Build}
}
