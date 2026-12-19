package restricted

import "net/http"

// @Routes /workloads
// @Access RESTRICTED
// @Exposure INTERNAL
type WorkloadController interface {
	// @Capability registry.workload.read
	// @TargetScope PLATFORM
	// @RequireWorkload true
	// @GET /{workloadId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.workload.create
	// @TargetScope PLATFORM
	// @RequireWorkload true
	// @POST /
	Create(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.workload.status
	// @TargetScope PLATFORM
	// @RequireWorkload true
	// @PATCH /{workloadId}/status
	ChangeStatus(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.key.register
	// @TargetScope PLATFORM
	// @RequireWorkload true
	// @POST /{workloadId}/keys
	RegisterKey(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.key.revoke
	// @TargetScope PLATFORM
	// @RequireWorkload true
	// @DELETE /{workloadId}/keys/{keyId}
	RevokeKey(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.grant.create
	// @TargetScope PLATFORM
	// @RequireWorkload true
	// @POST /{workloadId}/grants
	CreateGrant(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.grant.revoke
	// @TargetScope PLATFORM
	// @RequireWorkload true
	// @DELETE /{workloadId}/grants/{grantId}
	RevokeGrant(writer http.ResponseWriter, request *http.Request)
}
