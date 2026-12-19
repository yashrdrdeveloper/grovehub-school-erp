package routes

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	connectionrestricted "grovehub/services/integration/internal/app/controller/connection/restricted"
	mailrestricted "grovehub/services/integration/internal/app/controller/mail/restricted"
	providerrestricted "grovehub/services/integration/internal/app/controller/provider/restricted"
	webhookrestricted "grovehub/services/integration/internal/app/controller/webhook/restricted"
)

// @Routes /integrations
// PlatformRoutes returns Integration's generated route set. Mail reconciliation
// remains an Integration-owned route until the Communication service replaces it.
func PlatformRoutes(connections connectionrestricted.ConnectionController, providers providerrestricted.ProviderController, webhook webhookrestricted.WebhookController, mail mailrestricted.MailReconciliationController) platformbootstrap.Routes {
	var result platformbootstrap.Routes
	result = append(result, describeRestrictedConnectionRoutes(connections)...)
	result = append(result, describeRestrictedProviderRoutes(providers)...)
	result = append(result, describeRestrictedWebhookRoutes(webhook)...)
	result = append(result, describeRestrictedMailReconciliationRoutes(mail)...)
	return result
}
