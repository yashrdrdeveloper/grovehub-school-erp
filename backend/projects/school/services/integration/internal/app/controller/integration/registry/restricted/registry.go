package restricted

import "net/http"

// @Routes /integration/registry
// @Access RESTRICTED
// @Exposure INTERNAL
type RegistryController interface {
	// @Capability registry.project.read
	// @TargetScope PROJECT
	// @TargetProject projectId
	// @RequireWorkload true
	// @GET /projects/{projectId}
	GetProject(http.ResponseWriter, *http.Request)
	// @Capability registry.project.status
	// @TargetScope PROJECT
	// @TargetProject projectId
	// @RequireWorkload true
	// @PATCH /projects/{projectId}/status
	ChangeProjectStatus(http.ResponseWriter, *http.Request)

	// @Capability registry.tenant.read
	// @TargetScope TENANT
	// @TargetProject projectId
	// @TargetTenant tenantId
	// @RequireWorkload true
	// @GET /projects/{projectId}/tenants/{tenantId}
	GetTenant(http.ResponseWriter, *http.Request)
	// @Capability registry.tenant.create
	// @TargetScope PROJECT
	// @TargetProject projectId
	// @RequireWorkload true
	// @POST /projects/{projectId}/tenants
	CreateTenant(http.ResponseWriter, *http.Request)
	// @Capability registry.tenant.status
	// @TargetScope TENANT
	// @TargetProject projectId
	// @TargetTenant tenantId
	// @RequireWorkload true
	// @PATCH /projects/{projectId}/tenants/{tenantId}/status
	ChangeTenantStatus(http.ResponseWriter, *http.Request)
}
