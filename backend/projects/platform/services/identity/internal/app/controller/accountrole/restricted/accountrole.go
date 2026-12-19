package restricted

import "net/http"

// @Routes /account-roles
// @Access RESTRICTED
// @Exposure INTERNAL
type AccountRoleController interface {
	// @Capability identity.accountroles.get
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @GET /{accountId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.accountroles.preview
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /{accountId}/preview
	Preview(writer http.ResponseWriter, request *http.Request)
}
