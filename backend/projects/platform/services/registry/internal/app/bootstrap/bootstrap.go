// Package bootstrap defines Registry's runtime composition contract.
package bootstrap

import (
	"net/http"

	"grovehub/services/registry/client/authorization"
)

type Runtime interface {
	Authorization() authorization.Client
	RegisterHTTP(mux *http.ServeMux)
}
