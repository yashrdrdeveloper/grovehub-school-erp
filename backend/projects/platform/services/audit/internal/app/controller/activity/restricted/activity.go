package restricted

import "net/http"

// @Routes /
// @Access RESTRICTED
// @Exposure INTERNAL
type ActivityController interface {
	// @Capability audit.search
	// @TargetScope TENANT
	// @RequireActor true
	// @RequireWorkload true
	// @POST /search
	Search(writer http.ResponseWriter, request *http.Request)
}
