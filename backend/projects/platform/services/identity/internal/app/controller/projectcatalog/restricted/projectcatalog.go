package restricted

import "net/http"

// @Routes /capabilities
type ProjectCatalogController interface {
	// @POST /register
	Register(writer http.ResponseWriter, request *http.Request)

	// @POST /activate
	Activate(writer http.ResponseWriter, request *http.Request)

	// @POST /entitlements
	SetEntitlement(writer http.ResponseWriter, request *http.Request)

	// @POST /provision
	Provision(writer http.ResponseWriter, request *http.Request)
}
