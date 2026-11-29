package restricted

import "net/http"

// @Routes /mail/reconciliation
type MailReconciliationController interface {
	// @POST /search
	Search(writer http.ResponseWriter, request *http.Request)
}
