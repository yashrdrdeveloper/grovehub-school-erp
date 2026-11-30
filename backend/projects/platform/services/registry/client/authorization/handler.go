package authorization

import (
	"net/http"

	platformauthorization "grovehub/libs/platform/authorization"
)

type TokenSource = platformauthorization.TokenSource

func AuthenticatedHandler(destination http.Handler, source TokenSource) http.Handler {
	return platformauthorization.AuthenticatedHandler(destination, source)
}
