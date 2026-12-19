// Package restricted exposes the restricted Internal Tool Identity project catalog API.
package restricted

import "net/http"

// @Routes /identity/capabilities
// @Access RESTRICTED
// @Exposure INTERNAL
type ProjectCatalogController interface {
	// @Capability identity.capabilities.register
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /register
	Register(http.ResponseWriter, *http.Request)
	// @Capability identity.capabilities.activate
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /activate
	Activate(http.ResponseWriter, *http.Request)
	// @Capability identity.capabilities.entitlements
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /entitlements
	SetEntitlement(http.ResponseWriter, *http.Request)
	// @Capability identity.capabilities.provision
	// @TargetScope PROJECT
	// @RequireWorkload true
	// @POST /provision
	Provision(http.ResponseWriter, *http.Request)
}
