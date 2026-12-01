// Package restricted declares the private in-process account read contract.
package restricted

import "net/http"

// AccountController is registered only on the private client mux. The shared
// protected implementation invokes the guarded account service, so a caller
// still requires a verified tenant principal and the matching live permission.
// @Routes /accounts
type AccountController interface {
	// @GET /{accountId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @POST /search
	Search(writer http.ResponseWriter, request *http.Request)
}
