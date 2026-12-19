package restricted

import "net/http"

// @Routes /auth
// @Access RESTRICTED
// @Exposure INTERNAL
type AuthenticationController interface {
	// @Capability identity.auth.login
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /login
	// @RouteLimit 12
	Login(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.refresh
	// @TargetScope PROJECT
	// @POST /refresh
	// @RouteLimit 30
	// @IdentityProof COOKIE:Refresh
	// @RequireWorkload true
	Refresh(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.forgot
	// @TargetScope PROJECT
	// @RequireWorkload true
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
	ResetPassword(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.invitation.exchange
	// @TargetScope PROJECT
	// @POST /invitations/exchange
	// @RouteLimit 8
	// @IdentityProof BEARER:Invitation
	// @RequireWorkload true
	InvitationExchange(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.logout
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /logout
	Logout(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.logout.all
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /logout-all
	LogoutAll(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.change.password
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /change-password
	ChangePassword(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.reauthenticate
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /reauthenticate
	Reauthenticate(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.sessions
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @GET /sessions
	Sessions(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.sessions.revoke
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @DELETE /sessions/{sessionId}
	RevokeSession(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.me
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @GET /me
	Me(writer http.ResponseWriter, request *http.Request)
}
