package restricted

import "net/http"

// @Routes /integration/identity/auth
// @Access RESTRICTED
// @Exposure INTERNAL
type AuthenticationController interface {
	// @Capability identity.auth.login
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /login
	Login(http.ResponseWriter, *http.Request)
}
