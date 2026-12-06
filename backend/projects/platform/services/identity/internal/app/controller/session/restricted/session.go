package restricted

import "net/http"

// @Routes /auth/session
// @Access RESTRICTED
// @Exposure INTERNAL
type SessionController interface {
	// @Capability identity.auth.session.resolve
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /resolve
	Resolve(http.ResponseWriter, *http.Request)
}
