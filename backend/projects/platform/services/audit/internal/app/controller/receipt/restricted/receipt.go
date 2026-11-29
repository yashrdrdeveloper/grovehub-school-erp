package restricted

import "net/http"

// @Routes /projects/{projectId}/tenants/{tenantId}/mutation-receipts
type ReceiptController interface {
	// @POST /
	Write(writer http.ResponseWriter, request *http.Request)

	// @GET /{executionId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @POST /search
	Search(writer http.ResponseWriter, request *http.Request)
}
