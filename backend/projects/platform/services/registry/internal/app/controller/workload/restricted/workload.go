package restricted

import "net/http"

// @Routes /workloads
// @Access RESTRICTED
// @Exposure INTERNAL
type WorkloadController interface {
	// @GET /{workloadId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @POST /
	Create(writer http.ResponseWriter, request *http.Request)

	// @PATCH /{workloadId}/status
	ChangeStatus(writer http.ResponseWriter, request *http.Request)

	// @POST /{workloadId}/keys
	RegisterKey(writer http.ResponseWriter, request *http.Request)

	// @DELETE /{workloadId}/keys/{keyId}
	RevokeKey(writer http.ResponseWriter, request *http.Request)

	// @POST /{workloadId}/grants
	CreateGrant(writer http.ResponseWriter, request *http.Request)

	// @DELETE /{workloadId}/grants/{grantId}
	RevokeGrant(writer http.ResponseWriter, request *http.Request)
}
