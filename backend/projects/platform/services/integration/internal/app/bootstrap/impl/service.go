package impl

import (
	coredatabase "grovehub/libs/core/database"
	eventproducer "grovehub/services/integration/internal/app/events/producers/connection"
	connectionservice "grovehub/services/integration/internal/app/services/connection"
	connectionimpl "grovehub/services/integration/internal/app/services/connection/impl"
	"grovehub/services/integration/internal/app/services/connection/operations/action/delivery"
	providerservice "grovehub/services/integration/internal/app/services/provider"
	providerimpl "grovehub/services/integration/internal/app/services/provider/impl"
)

func (b *composition) newServices(adapters adapterDependencies, producer eventproducer.Producer) (connectionservice.ConnectionService, providerservice.ProviderService, error) {
	repositories := b.newRepositories()
	service, err := connectionimpl.NewConnectionService(
		coredatabase.NewUnitOfWork(b.db), producer, repositories.connections,
		repositories.oauthStates, repositories.credentials, repositories.tests, repositories.senders, repositories.watches,
		adapters.registry, adapters.actions, adapters.oauth,
		adapters.watcher, adapters.oauthConfigured, adapters.key,
		adapters.push.Topic, newValidator(), newMapper(),
		delivery.New(repositories.deliveries),
	)
	if err != nil {
		return nil, nil, err
	}
	providerService := providerimpl.NewProviderService(adapters.registry, adapters.actions, adapters.oauth)
	return connectionimpl.WithTenantState(service, b.registry.TenantState()), providerService, nil
}
