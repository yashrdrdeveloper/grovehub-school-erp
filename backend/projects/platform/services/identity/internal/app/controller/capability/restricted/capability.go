package restricted

import "net/http"

// @Routes /capabilities
// @Access RESTRICTED
// @Exposure INTERNAL
type CapabilityController interface {
	// @Capability identity.capabilities.me
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @GET /me
	Discover(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.capabilities.permissions
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @GET /permissions
	Catalog(writer http.ResponseWriter, request *http.Request)
}
