package protected

import "net/http"

// @Routes /capabilities
// @Access PROTECTED
// @Exposure EXTERNAL
type CapabilityController interface {
	// @Capability identity.capabilities.me
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @GET /me
	Discover(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.capabilities.permissions
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @GET /permissions
	Catalog(writer http.ResponseWriter, request *http.Request)
}
