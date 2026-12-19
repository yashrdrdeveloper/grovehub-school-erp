// Package restricted exposes the restricted School Registry tenant API.
package restricted

import "net/http"

// @Routes /registry
// @Access RESTRICTED
// @Exposure INTERNAL
type TenantController interface {
	// @Capability registry.tenant.read
	// @TargetScope TENANT
	// @TargetProject projectId
	// @TargetTenant tenantId
	// @RequireWorkload true
	// @GET /projects/{projectId}/tenants/{tenantId}
	Get(http.ResponseWriter, *http.Request)
	// @Capability registry.tenant.create
	// @TargetScope PROJECT
	// @TargetProject projectId
	// @RequireWorkload true
	// @POST /projects/{projectId}/tenants
	Create(http.ResponseWriter, *http.Request)
	// @Capability registry.tenant.status
	// @TargetScope TENANT
	// @TargetProject projectId
	// @TargetTenant tenantId
	// @RequireWorkload true
	// @PATCH /projects/{projectId}/tenants/{tenantId}/status
	ChangeStatus(http.ResponseWriter, *http.Request)
}
