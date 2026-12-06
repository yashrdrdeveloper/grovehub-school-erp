package routes

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	connectionprotected "grovehub/services/integration/internal/app/controller/connection/protected"
	connectionpublic "grovehub/services/integration/internal/app/controller/connection/public"
	mailrestricted "grovehub/services/integration/internal/app/controller/mail/restricted"
	providerrestricted "grovehub/services/integration/internal/app/controller/provider/restricted"
	webhookrestricted "grovehub/services/integration/internal/app/controller/webhook/restricted"
)

// @Routes /integrations
// PlatformRoutes returns Integration's generated route set. Mail reconciliation
// remains an Integration-owned route until the Communication service replaces it.
func PlatformRoutes(connectionsPublic connectionpublic.ConnectionController, connectionsProtected connectionprotected.ConnectionController, providers providerrestricted.ProviderController, webhook webhookrestricted.WebhookController, mail mailrestricted.MailReconciliationController) platformbootstrap.Routes {
	var result platformbootstrap.Routes
	result = append(result, describePublicConnectionRoutes(connectionsPublic)...)
	result = append(result, describeProtectedConnectionRoutes(connectionsProtected)...)
	result = append(result, describeRestrictedProviderRoutes(providers)...)
	result = append(result, describeRestrictedWebhookRoutes(webhook)...)
	result = append(result, describeRestrictedMailReconciliationRoutes(mail)...)
	return result
}
