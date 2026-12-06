package restricted

import "net/http"

// @Routes /capabilities
// @Access RESTRICTED
// @Exposure INTERNAL
type ProjectCatalogController interface {
	// @Capability identity.capabilities.register
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /register
	Register(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.capabilities.activate
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /activate
	Activate(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.capabilities.entitlements
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /entitlements
	SetEntitlement(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.capabilities.provision
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /provision
	Provision(writer http.ResponseWriter, request *http.Request)
}
