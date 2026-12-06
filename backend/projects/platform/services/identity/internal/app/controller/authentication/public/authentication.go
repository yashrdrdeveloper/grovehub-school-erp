package public

import "net/http"

// @Routes /auth
// @Access PUBLIC
// @Exposure EXTERNAL
type AuthenticationController interface {
	// @Capability identity.auth.login
	// @TargetScope PROJECT
	// @POST /login
	// @RouteLimit 12
	Login(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.refresh
	// @TargetScope PROJECT
	// @POST /refresh
	// @RouteLimit 30
	// @IdentityProof COOKIE:Refresh
	// @RequireWorkload true
	// @CSRF true
	Refresh(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.forgot
	// @TargetScope PROJECT
	// @POST /forgot-password
	// @RouteLimit 5
	ForgotPassword(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.recovery.validate
	// @TargetScope PROJECT
	// @GET /recovery/validate
	// @IdentityProof BEARER:Recovery
	// @RequireWorkload true
	RecoveryValidate(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.invitation.validate
	// @TargetScope PROJECT
	// @GET /invitations/validate
	// @IdentityProof BEARER:Invitation
	// @RequireWorkload true
	InvitationValidate(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.recovery.exchange
	// @TargetScope PROJECT
	// @POST /recovery/exchange
	// @RouteLimit 8
	// @IdentityProof BEARER:Recovery
	// @RequireWorkload true
	RecoveryExchange(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.reset.status
	// @TargetScope PROJECT
	// @GET /reset-password/status
	// @IdentityProof COOKIE:Reset
	// @RequireWorkload true
	ResetGrantStatus(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.reset
	// @TargetScope PROJECT
	// @POST /reset-password
	// @IdentityProof COOKIE:Reset
	// @RequireWorkload true
	// @CSRF true
	ResetPassword(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.invitation.exchange
	// @TargetScope PROJECT
	// @POST /invitations/exchange
	// @RouteLimit 8
	// @IdentityProof BEARER:Invitation
	// @RequireWorkload true
	InvitationExchange(writer http.ResponseWriter, request *http.Request)
}
