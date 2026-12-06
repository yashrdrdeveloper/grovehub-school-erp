package restricted

import "net/http"

// @Routes /projects
// @Access RESTRICTED
// @Exposure INTERNAL
type TenantController interface {
	// @GET /{projectId}/tenants/{tenantId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @POST /{projectId}/tenants
	Create(writer http.ResponseWriter, request *http.Request)

	// @PATCH /{projectId}/tenants/{tenantId}/status
	ChangeStatus(writer http.ResponseWriter, request *http.Request)
}
