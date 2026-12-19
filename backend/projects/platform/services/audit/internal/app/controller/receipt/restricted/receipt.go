package restricted

import "net/http"

// @Routes /projects/{projectId}/tenants/{tenantId}/mutation-receipts
// @Access RESTRICTED
// @Exposure INTERNAL
type ReceiptController interface {
	// @Capability audit.receipt.write
	// @TargetScope TENANT
	// @TargetProject projectId
	// @TargetTenant tenantId
	// @RequireWorkload true
	// @POST /
	Write(writer http.ResponseWriter, request *http.Request)

	// @Capability audit.receipt.read
	// @TargetScope TENANT
	// @TargetProject projectId
	// @TargetTenant tenantId
	// @RequireWorkload true
	// @GET /{executionId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @Capability audit.receipt.read
	// @TargetScope TENANT
	// @TargetProject projectId
	// @TargetTenant tenantId
	// @RequireWorkload true
	// @POST /search
	Search(writer http.ResponseWriter, request *http.Request)
}
