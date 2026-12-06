package restricted

import "net/http"

// @Routes /workloads
// @Access RESTRICTED
// @Exposure INTERNAL
type WorkloadController interface {
	// @Capability registry.workload.read
	// @TargetScope PLATFORM
	// @GET /{workloadId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.workload.create
	// @TargetScope PLATFORM
	// @POST /
	Create(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.workload.status
	// @TargetScope PLATFORM
	// @PATCH /{workloadId}/status
	ChangeStatus(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.key.register
	// @TargetScope PLATFORM
	// @POST /{workloadId}/keys
	RegisterKey(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.key.revoke
	// @TargetScope PLATFORM
	// @DELETE /{workloadId}/keys/{keyId}
	RevokeKey(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.grant.create
	// @TargetScope PLATFORM
	// @POST /{workloadId}/grants
	CreateGrant(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.grant.revoke
	// @TargetScope PLATFORM
	// @DELETE /{workloadId}/grants/{grantId}
	RevokeGrant(writer http.ResponseWriter, request *http.Request)
}
