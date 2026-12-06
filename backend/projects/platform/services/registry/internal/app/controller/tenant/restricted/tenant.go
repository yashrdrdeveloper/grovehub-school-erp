package restricted

import "net/http"

// @Routes /projects
// @Access RESTRICTED
// @Exposure INTERNAL
type TenantController interface {
	// @Capability registry.tenant.read
	// @TargetScope TENANT
	// @TargetProject projectId
	// @TargetTenant tenantId
	// @GET /{projectId}/tenants/{tenantId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.tenant.create
	// @TargetScope PROJECT
	// @TargetProject projectId
	// @POST /{projectId}/tenants
	Create(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.tenant.status
	// @TargetScope TENANT
	// @TargetProject projectId
	// @TargetTenant tenantId
	// @PATCH /{projectId}/tenants/{tenantId}/status
	ChangeStatus(writer http.ResponseWriter, request *http.Request)
}
