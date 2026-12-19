package impl

import (
	mailcapability "grovehub/services/integration/internal/app/adapters/mail"
	integrationconfig "grovehub/services/integration/internal/app/config"
	connectionrestricted "grovehub/services/integration/internal/app/controller/connection/restricted"
	connectionimpl "grovehub/services/integration/internal/app/controller/connection/restricted/impl"
	providerrestricted "grovehub/services/integration/internal/app/controller/provider/restricted"
	providerrestrictedimpl "grovehub/services/integration/internal/app/controller/provider/restricted/impl"
	webhookrestricted "grovehub/services/integration/internal/app/controller/webhook/restricted"
	webhookrestrictedimpl "grovehub/services/integration/internal/app/controller/webhook/restricted/impl"
	connectionservice "grovehub/services/integration/internal/app/services/connection"
	providerservice "grovehub/services/integration/internal/app/services/provider"
)

// Restricted Connection routes share the service-owned controller implementation.

func (b *composition) newRoutes(connections connectionservice.ConnectionService, providers providerservice.ProviderService, push integrationconfig.GmailPush, verifier webhookrestricted.PushVerifier, decoder mailcapability.PushDecoder) (connectionrestricted.ConnectionController, providerrestricted.ProviderController, webhookrestricted.WebhookController) {
	return connectionimpl.New(connections),
		providerrestrictedimpl.NewProviderController(providers),
		webhookrestrictedimpl.New(connections, verifier, decoder, push.Enabled())
}
