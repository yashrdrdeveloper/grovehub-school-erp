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
	validatorimpl "grovehub/services/integration/internal/app/validators/connection/impl"
)

func (b *builder) newServices(providers providerDependencies, producer eventproducer.ChangedProducer) (connectionservice.ConnectionService, providerservice.ProviderService, error) {
	connections, watches := b.newRepository()
	service, err := connectionimpl.NewConnectionService(
		coredatabase.NewUnitOfWork(b.db), b.eventStore, connections,
		oauthstateimpl.New(b.db), oauthcredentialimpl.New(b.db), connectiontestimpl.New(b.db), sendermailimpl.New(b.db), watches,
		providers.registry, providers.actions, providers.oauth,
		providers.gmail, providers.outlook, providers.key,
		providers.push.Topic, producer, validatorimpl.NewConnectionValidator(), mapperimpl.NewConnectionMapper(),
		delivery.New(deliveryrepo.New(b.db)),
	)
	if err != nil {
		return nil, nil, err
	}
	providerService := providerimpl.NewProviderService(providers.registry, providers.actions, providers.oauth)
	return connectionimpl.WithTenantState(service, b.registry.TenantState()), providerService, nil
}
