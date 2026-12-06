package protected

import "net/http"

// @Routes /auth
// @Access PROTECTED
// @Exposure EXTERNAL
type AuthenticationController interface {
	// @Capability identity.auth.logout
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /logout
	Logout(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.logout.all
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /logout-all
	LogoutAll(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.change.password
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /change-password
	ChangePassword(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.reauthenticate
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /reauthenticate
	Reauthenticate(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.sessions
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @GET /sessions
	Sessions(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.sessions.revoke
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @DELETE /sessions/{sessionId}
	RevokeSession(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.auth.me
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @GET /me
	Me(writer http.ResponseWriter, request *http.Request)
}
