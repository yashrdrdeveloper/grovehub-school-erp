// Package restricted exposes the restricted Integration Identity Account API.
package restricted

import "net/http"

// @Routes /integration/identity
// @Access RESTRICTED
// @Exposure INTERNAL
type AccountController interface {
	// @Capability identity.accounts.create
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /accounts
	Create(http.ResponseWriter, *http.Request)
	// @Capability identity.accounts.get
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @GET /accounts/{accountId}
	Get(http.ResponseWriter, *http.Request)
	// @Capability identity.accounts.search
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /accounts/search
	Search(http.ResponseWriter, *http.Request)
}
