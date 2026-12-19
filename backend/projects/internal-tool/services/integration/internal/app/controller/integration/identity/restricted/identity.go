package restricted

import "net/http"

// @Routes /integration/identity
// @Access RESTRICTED
// @Exposure INTERNAL
type IdentityController interface {
	// @Capability identity.accounts.create
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /accounts
	CreateAccount(http.ResponseWriter, *http.Request)
	// @Capability identity.accounts.get
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @GET /accounts/{accountId}
	GetAccount(http.ResponseWriter, *http.Request)
	// @Capability identity.accounts.search
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /accounts/search
	SearchAccounts(http.ResponseWriter, *http.Request)

	// @Capability identity.capabilities.register
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /capabilities/register
	RegisterCapabilities(http.ResponseWriter, *http.Request)
	// @Capability identity.capabilities.activate
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /capabilities/activate
	ActivateCapabilities(http.ResponseWriter, *http.Request)
	// @Capability identity.capabilities.entitlements
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /capabilities/entitlements
	SetEntitlement(http.ResponseWriter, *http.Request)
	// @Capability identity.capabilities.provision
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /capabilities/provision
	ProvisionCapabilities(http.ResponseWriter, *http.Request)
}
