package protected

import "net/http"

// @Routes /account-roles
// @Access PROTECTED
// @Exposure EXTERNAL
type AccountRoleController interface {
	// @Capability identity.accountroles.get
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @GET /{accountId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.accountroles.preview
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /{accountId}/preview
	Preview(writer http.ResponseWriter, request *http.Request)
}
