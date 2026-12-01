// Package restricted declares the private in-process Account read contract.
package restricted

import "net/http"

// AccountController is deliberately not annotated: the platform generator
// rewrites protected routes to restricted paths in restricted-only mode.
// Private client registration is separate from that externally mounted graph.
type AccountController interface {
	Get(writer http.ResponseWriter, request *http.Request)
	Search(writer http.ResponseWriter, request *http.Request)
}
