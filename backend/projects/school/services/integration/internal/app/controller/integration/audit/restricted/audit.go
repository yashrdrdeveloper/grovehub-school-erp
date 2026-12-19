package restricted

import "net/http"

// @Routes /integration/audit
// @Access RESTRICTED
// @Exposure INTERNAL
type IntegrationAuditController interface {
	// @Capability audit.search
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /search
	SearchActivity(http.ResponseWriter, *http.Request)

	// @Capability audit.project-activity.write
	// @TargetScope PROJECT
	// @TargetProject projectId
	// @RequireWorkload true
	// @POST /projects/{projectId}/activities
	WriteProjectActivity(http.ResponseWriter, *http.Request)
	// @Capability audit.project-activity.read
	// @TargetScope PROJECT
	// @TargetProject projectId
	// @RequireWorkload true
	// @POST /projects/{projectId}/activities/search
	SearchProjectActivities(http.ResponseWriter, *http.Request)

	// @Capability audit.receipt.write
	// @TargetScope TENANT
	// @TargetProject projectId
	// @TargetTenant tenantId
	// @RequireWorkload true
	// @POST /projects/{projectId}/tenants/{tenantId}/mutation-receipts
	WriteReceipt(http.ResponseWriter, *http.Request)
	// @Capability audit.receipt.read
	// @TargetScope TENANT
	// @TargetProject projectId
	// @TargetTenant tenantId
	// @RequireWorkload true
	// @GET /projects/{projectId}/tenants/{tenantId}/mutation-receipts/{executionId}
	GetReceipt(http.ResponseWriter, *http.Request)
	// @Capability audit.receipt.read
	// @TargetScope TENANT
	// @TargetProject projectId
	// @TargetTenant tenantId
	// @RequireWorkload true
	// @POST /projects/{projectId}/tenants/{tenantId}/mutation-receipts/search
	SearchReceipts(http.ResponseWriter, *http.Request)
}
