// Package restricted exposes the restricted Integration Identity Project Catalog API.
package restricted

import "net/http"

// @Routes /integration/identity
// @Access RESTRICTED
// @Exposure INTERNAL
type ProjectCatalogController interface {
	// @Capability identity.capabilities.register
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /capabilities/register
	Register(http.ResponseWriter, *http.Request)
	// @Capability identity.capabilities.activate
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /capabilities/activate
	Activate(http.ResponseWriter, *http.Request)
	// @Capability identity.capabilities.entitlements
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /capabilities/entitlements
	SetEntitlement(http.ResponseWriter, *http.Request)
	// @Capability identity.capabilities.provision
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /capabilities/provision
	Provision(http.ResponseWriter, *http.Request)
}
