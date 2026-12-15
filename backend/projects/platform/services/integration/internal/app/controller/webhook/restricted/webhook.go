package restricted

import (
	"context"
	"net/http"
)

type PushVerifier interface {
	Verify(context.Context, string) error
}

// Webhook endpoints are workload-protected by the Launcher gateway.
// @Routes /webhooks
// @Access RESTRICTED
// @Exposure INTERNAL
type WebhookController interface {
	// @RequireWorkload true
	// @RequireProvider true
	// @POST /gmail
	GmailPush(http.ResponseWriter, *http.Request)
}
