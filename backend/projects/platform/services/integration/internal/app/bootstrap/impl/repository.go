package impl

import (
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	connectionimpl "grovehub/services/integration/internal/app/repository/connection/impl"
	testrepo "grovehub/services/integration/internal/app/repository/connectiontest"
	testimpl "grovehub/services/integration/internal/app/repository/connectiontest/impl"
	deliveryrepo "grovehub/services/integration/internal/app/repository/maildelivery"
	deliveryimpl "grovehub/services/integration/internal/app/repository/maildelivery/impl"
	credentialrepo "grovehub/services/integration/internal/app/repository/oauthcredential"
	credentialimpl "grovehub/services/integration/internal/app/repository/oauthcredential/impl"
	staterepo "grovehub/services/integration/internal/app/repository/oauthstate"
	stateimpl "grovehub/services/integration/internal/app/repository/oauthstate/impl"
	senderrepo "grovehub/services/integration/internal/app/repository/systemmailsender"
	senderimpl "grovehub/services/integration/internal/app/repository/systemmailsender/impl"
	watchrepo "grovehub/services/integration/internal/app/repository/webhooksubscription"
	watchimpl "grovehub/services/integration/internal/app/repository/webhooksubscription/impl"
)

type repositories struct {
	connections connectionrepo.ConnectionRepository
	watches     watchrepo.WatchRepository
	oauthStates staterepo.Repository
	credentials credentialrepo.Repository
	tests       testrepo.Repository
	senders     senderrepo.Repository
	deliveries  deliveryrepo.Repository
}

func (b *composition) newRepositories() repositories {
	return repositories{connections: connectionimpl.NewConnectionRepository(b.db), watches: watchimpl.NewWatchRepository(b.db),
		oauthStates: stateimpl.New(b.db), credentials: credentialimpl.New(b.db), tests: testimpl.New(b.db), senders: senderimpl.New(b.db), deliveries: deliveryimpl.New(b.db)}
}
