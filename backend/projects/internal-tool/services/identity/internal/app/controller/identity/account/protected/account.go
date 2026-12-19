// Package protected exposes authenticated Internal Tool Identity account operations.
package protected

import "net/http"

// @Routes /identity/accounts
// @Access PROTECTED
// @Exposure EXTERNAL
type AccountController interface {
	// @Capability identity.accounts.create
	// @TargetScope TENANT
	// @RequireActor true
	// @POST /
	Create(http.ResponseWriter, *http.Request)
	// @Capability identity.accounts.get
	// @TargetScope TENANT
	// @RequireActor true
	// @GET /{accountId}
	Get(http.ResponseWriter, *http.Request)
	// @Capability identity.accounts.search
	// @TargetScope TENANT
	// @RequireActor true
	// @POST /search
	Search(http.ResponseWriter, *http.Request)
}
