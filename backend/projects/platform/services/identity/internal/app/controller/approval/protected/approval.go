package protected

import "net/http"

// @Routes /approvals
// @Access PROTECTED
// @Exposure EXTERNAL
type ApprovalController interface {
	// @Capability identity.approvals.history
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /history/search
	History(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.approvals.inbox
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /inbox/search
	Inbox(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.approvals.count
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @GET /inbox/count
	PendingCount(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.approvals.get
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @GET /{requestId}
	Detail(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.approvals.lifecycle
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /lifecycle
	SubmitLifecycle(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.approvals.permissions
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /permissions
	SubmitPermissions(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.approvals.assignments
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /assignments
	SubmitAssignment(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.approvals.approve
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /{requestId}/approve
	Approve(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.approvals.reject
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /{requestId}/reject
	Reject(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.approvals.cancel
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /{requestId}/cancel
	Cancel(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.approvals.execute
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /{requestId}/execute
	Execute(writer http.ResponseWriter, request *http.Request)
}
