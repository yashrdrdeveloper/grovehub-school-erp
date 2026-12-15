package impl

import (
	mailcapability "grovehub/services/integration/internal/app/adapters/mail"
	integrationconfig "grovehub/services/integration/internal/app/config"
	connectionprotected "grovehub/services/integration/internal/app/controller/connection/protected"
	connectionprotectedimpl "grovehub/services/integration/internal/app/controller/connection/protected/impl"
	connectionpublic "grovehub/services/integration/internal/app/controller/connection/public"
	connectionpublicimpl "grovehub/services/integration/internal/app/controller/connection/public/impl"
	providerrestricted "grovehub/services/integration/internal/app/controller/provider/restricted"
	providerrestrictedimpl "grovehub/services/integration/internal/app/controller/provider/restricted/impl"
	webhookrestricted "grovehub/services/integration/internal/app/controller/webhook/restricted"
	webhookrestrictedimpl "grovehub/services/integration/internal/app/controller/webhook/restricted/impl"
	connectionservice "grovehub/services/integration/internal/app/services/connection"
	providerservice "grovehub/services/integration/internal/app/services/provider"
)

// Each access tier owns its controller implementation. No cross-tier shared
// controller implementation or redundant forwarding wrapper is required.

func (b *composition) newRoutes(connections connectionservice.ConnectionService, providers providerservice.ProviderService, push integrationconfig.GmailPush, verifier webhookrestricted.PushVerifier, decoder mailcapability.PushDecoder) (connectionpublic.ConnectionController, connectionprotected.ConnectionController, providerrestricted.ProviderController, webhookrestricted.WebhookController) {
	return connectionpublicimpl.New(connections),
		connectionprotectedimpl.New(connections),
		providerrestrictedimpl.NewProviderController(providers),
		webhookrestrictedimpl.New(connections, verifier, decoder, push.Enabled())
}
