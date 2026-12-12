package restricted

import "net/http"

// @Routes /mail/reconciliation
// @Access RESTRICTED
// @Exposure INTERNAL
type MailReconciliationController interface {
	// @Capability integration.mail.reconciliation.read
	// @TargetScope PLATFORM
	// @RequireActor false
	// @RequireWorkload true
	// @POST /search
	Search(writer http.ResponseWriter, request *http.Request)
}
