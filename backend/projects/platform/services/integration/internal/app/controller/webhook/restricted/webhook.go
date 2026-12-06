package restricted

import "net/http"

// Webhook endpoints are workload-protected by the Launcher gateway.
// @Routes /webhooks
// @Access RESTRICTED
// @Exposure INTERNAL
type WebhookController interface {
	// @RequireWorkload true
	// @POST /gmail
	GmailPush(http.ResponseWriter, *http.Request)
}
