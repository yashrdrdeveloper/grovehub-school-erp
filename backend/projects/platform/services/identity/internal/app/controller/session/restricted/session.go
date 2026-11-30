package restricted

import "net/http"

// @Routes /auth/session
type SessionController interface {
	// @POST /resolve
	Resolve(http.ResponseWriter, *http.Request)
}
