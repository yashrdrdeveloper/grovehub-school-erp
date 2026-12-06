package public

import "net/http"

// @Routes /providers
// @Access PUBLIC
// @Exposure EXTERNAL
type ProviderController interface {
	// @Capability internal.integration.catalog.read
	// @TargetScope PLATFORM
	// @GET /
	Providers(http.ResponseWriter, *http.Request)
	// @Capability internal.integration.catalog.read
	// @TargetScope PLATFORM
	// @GET /{provider}
	Provider(http.ResponseWriter, *http.Request)
}
