package protected

import "net/http"

// @Routes /accounts
// @Access PROTECTED
// @Exposure EXTERNAL
type AccountController interface {
	// @Capability identity.accounts.create
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /
	Create(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.accounts.search
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /search
	Search(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.accounts.roles
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @GET /roles
	Roles(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.accounts.get
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @GET /{accountId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.accounts.person
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @GET /{accountId}/person
	PersonProfile(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.accounts.update
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @PATCH /{accountId}
	Update(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.accounts.suspend
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @PATCH /{accountId}/suspend
	Suspend(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.accounts.activate
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @PATCH /{accountId}/activate
	Activate(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.accounts.deactivate
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @PATCH /{accountId}/deactivate
	Deactivate(writer http.ResponseWriter, request *http.Request)

	// @Capability identity.accounts.resend
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireAuthorization true
	// @POST /{accountId}/resend-invitation
	Resend(writer http.ResponseWriter, request *http.Request)
}
