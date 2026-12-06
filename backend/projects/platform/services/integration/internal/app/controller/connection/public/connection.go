package public

import "net/http"

// OAuth callbacks validate their own state; an access session is not required.
// @Routes /connections
// @Access PUBLIC
// @Exposure EXTERNAL
type ConnectionController interface {
	// @Capability integration.oauth.callback
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @GET /oauth/{provider}/callback
	FinishOAuth(http.ResponseWriter, *http.Request)
}
