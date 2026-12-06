package restricted

import "net/http"

// @Routes /providers
// @Access RESTRICTED
// @Exposure INTERNAL
type ProviderController interface {
	// @Capability internal.integration.catalog.read
	// @TargetScope PLATFORM
	// @RequireActor false
	// @RequireWorkload true
	// @GET /
	Providers(http.ResponseWriter, *http.Request)
	// @Capability integration.provider
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @GET /{provider}
	Provider(http.ResponseWriter, *http.Request)
}
