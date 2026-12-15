// Package impl assembles Integration without exposing its repositories/providers.
package impl

import (
	"context"
	platformbootstrap "grovehub/libs/platform/bootstrap"

	"errors"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"log/slog"

	"gorm.io/gorm"

	servicehelpers "grovehub/services/integration/internal/app/services/security/impl"

	identityaccessor "grovehub/services/integration/internal/app/accessor/identity"
	infrastructure "grovehub/services/integration/internal/app/accessor/infrastructure"
	infrastructureimpl "grovehub/services/integration/internal/app/accessor/infrastructure/impl"
	registryaccessor "grovehub/services/integration/internal/app/accessor/registry"

	messaging "grovehub/services/infrastructure/client/messaging"

	bootstrap "grovehub/services/integration/internal/app/bootstrap"
	bootstrapconstants "grovehub/services/integration/internal/app/bootstrap/constants"
	integrationconfig "grovehub/services/integration/internal/app/config"
	configimpl "grovehub/services/integration/internal/app/config/impl"
)

type composition struct {
	logger     *slog.Logger
	db         *gorm.DB
	messaging  messaging.MessagingClient
	publisher  infrastructure.Publisher
	eventStore infrastructure.EventStore
	devAuth    integrationconfig.DevAuth
	registry   registryaccessor.Accessor
	identity   identityaccessor.Accessor
}

func Build(ctx context.Context, input bootstrap.Dependencies) (bootstrap.Runtime, error) {
	b := &composition{
		logger: input.Logger, db: input.DB, messaging: input.Events,
		publisher:  infrastructureimpl.NewPublisher(input.Events),
		eventStore: infrastructureimpl.NewEventStore(input.EventStore),
		devAuth:    input.DevAuth, registry: input.Registry, identity: input.Identity,
	}
	if ctx == nil {
		return nil, context.Canceled
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if b.db == nil {
		return nil, errors.New(errorconstants.IntegrationBootstrapRequiresADatabaseMessage)
	}
	if b.messaging == nil {
		return nil, errors.New(errorconstants.IntegrationBootstrapRequiresInfrastructureMessagingMessage)
	}
	if b.eventStore == nil {
		return nil, errors.New(errorconstants.IntegrationBootstrapRequiresAnInfrastructureEventStoreMessage)
	}
	if b.identity == nil {
		return nil, errors.New(errorconstants.IntegrationBootstrapRequiresIdentitySessionVerificationMessage)
	}
	if b.registry == nil || b.registry.Authorization() == nil || b.registry.TenantState() == nil {
		return nil, errors.New(errorconstants.IntegrationBootstrapRequiresRegistryAuthorizationAndTenantStateMessage)
	}
	if b.logger == nil {
		b.logger = slog.Default()
	}
	if b.devAuth.Enabled {
		b.logger.Warn(bootstrapconstants.DevelopmentAuthenticationWarning)
	}
	adapters, err := b.newAdapters(configimpl.LoadProviders())
	if err != nil {
		return nil, err
	}
	eventProducer := b.newEvents()
	connections, providerService, err := b.newServices(adapters, eventProducer)
	if err != nil {
		return nil, err
	}
	webhookVerifier, decoder := newWebhookVerifier(adapters.push)
	connectionsPublic, connectionsProtected, providersPublic, webhooksRestricted := b.newRoutes(connections, providerService, adapters.push, webhookVerifier, decoder)
	client := b.newClient(connections, providerService)
	mailClient := NewMailClient(b.db)
	mailRoute := newMailController(mailClient)
	return &runtime{connectionPublic: connectionsPublic, connectionProtected: connectionsProtected, providerPublic: providersPublic, webhookRestricted: webhooksRestricted, mailRestricted: mailRoute, client: client, mailClient: mailClient, routeVerifier: servicehelpers.NewRouteVerifier(adapters.push.Enabled(), webhookVerifier, b.registry.Authorization(), b.identity), workers: newWorkers(connections, b.logger, adapters.push.Enabled() && adapters.gmailAvailable)}, nil
}

// NewBootstrap returns the service's typed construction contract.
func NewBootstrap() bootstrap.Bootstrap {
	return platformbootstrap.BootstrapRegistration[bootstrap.Dependencies, bootstrap.Runtime]{BuildRuntime: Build}
}
