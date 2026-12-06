package public

import "net/http"

// @Routes /accounts
// @Access PUBLIC
// @Exposure EXTERNAL
// Invitation setup is proof/grant protected, not open account registration.
type ActivationController interface {
	// @Capability identity.auth.setup.status
	// @TargetScope PROJECT
	// @GET /setup/status
	// @IdentityProof COOKIE:Setup
	// @RequireWorkload true
	SetupStatus(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.setup
	// @TargetScope PROJECT
	// @POST /setup
	// @IdentityProof COOKIE:Setup
	// @RequireWorkload true
	// @CSRF true
	Setup(writer http.ResponseWriter, request *http.Request)
}
