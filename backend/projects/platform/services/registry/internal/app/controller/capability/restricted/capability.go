package restricted

import "net/http"

// @Routes /capabilities
// @Access RESTRICTED
// @Exposure INTERNAL
type CapabilityController interface {
	// @POST /
	Register(writer http.ResponseWriter, request *http.Request)
}
