package impl

import (
	client "grovehub/services/infrastructure/client/messaging"
	messagingadapter "grovehub/services/infrastructure/internal/app/adapters/messaging"

	config "grovehub/services/infrastructure/internal/app/config/messaging"
	messagingservice "grovehub/services/infrastructure/internal/app/services/messaging"
	serviceimpl "grovehub/services/infrastructure/internal/app/services/messaging/impl"
	"grovehub/services/infrastructure/internal/app/services/messaging/strategies"
)

// newMessaging assembles provider-neutral services, not an HTTP controller.
func (b *composition) newMessaging(store client.EventStore, adapter messagingadapter.MessagingAdapter) (messagingservice.Service, error) {
	registry := strategies.NewRegistry[strategies.Strategy]()
	registry.Register(config.ProviderNATS, adapter)
	return serviceimpl.NewMessagingService(b.settings.Provider, registry, store)
}
