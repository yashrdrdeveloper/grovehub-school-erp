package restricted

import "net/http"

// @Routes /capabilities
type CapabilityController interface {
	// @POST /
	Register(writer http.ResponseWriter, request *http.Request)
}
