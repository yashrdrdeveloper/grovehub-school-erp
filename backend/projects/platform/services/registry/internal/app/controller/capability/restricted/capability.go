package restricted

import "net/http"

// @Routes /capabilities
// @Access RESTRICTED
// @Exposure INTERNAL
type CapabilityController interface {
	// @Capability registry.capability.register
	// @TargetScope PLATFORM
	// @POST /
	Register(writer http.ResponseWriter, request *http.Request)
}
