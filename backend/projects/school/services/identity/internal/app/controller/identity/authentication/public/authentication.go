package public

import "net/http"

// @Routes /identity/auth
// @Access PUBLIC
// @Exposure EXTERNAL
type AuthenticationController interface {
	// @POST /login
	Login(http.ResponseWriter, *http.Request)
}
