package impl

import (
	coredatabase "grovehub/libs/core/database"
	eventproducer "grovehub/services/integration/internal/app/events/producers/connection"
	mapperimpl "grovehub/services/integration/internal/app/mappers/connection/impl"
	connectiontestimpl "grovehub/services/integration/internal/app/repository/connectiontest/impl"
	deliveryrepo "grovehub/services/integration/internal/app/repository/maildelivery/impl"
	oauthcredentialimpl "grovehub/services/integration/internal/app/repository/oauthcredential/impl"
	oauthstateimpl "grovehub/services/integration/internal/app/repository/oauthstate/impl"
	sendermailimpl "grovehub/services/integration/internal/app/repository/systemmailsender/impl"
	connectionservice "grovehub/services/integration/internal/app/services/connection"
	connectionimpl "grovehub/services/integration/internal/app/services/connection/impl"
	"grovehub/services/integration/internal/app/services/connection/operations/action/delivery"
	providerservice "grovehub/services/integration/internal/app/services/provider"
	providerimpl "grovehub/services/integration/internal/app/services/provider/impl"
)

func (b *builder) newServices(adapters adapterDependencies, producer eventproducer.Producer) (connectionservice.ConnectionService, providerservice.ProviderService, error) {
	connections, watches := b.newRepository()
	service, err := connectionimpl.NewConnectionService(
		coredatabase.NewUnitOfWork(b.db), producer, connections,
		oauthstateimpl.New(b.db), oauthcredentialimpl.New(b.db), connectiontestimpl.New(b.db), sendermailimpl.New(b.db), watches,
		adapters.registry, adapters.actions, adapters.oauth,
		adapters.gmail, (adapters.gmail != nil || adapters.outlook != nil), adapters.key,
		adapters.push.Topic, b.connectionValidator, mapperimpl.NewConnectionMapper(),
		delivery.New(deliveryrepo.New(b.db)),
	)
	if err != nil {
		return nil, nil, err
	}
	providerService := providerimpl.NewProviderService(adapters.registry, adapters.actions, adapters.oauth)
	return connectionimpl.WithTenantState(service, b.registry.TenantState()), providerService, nil
}
