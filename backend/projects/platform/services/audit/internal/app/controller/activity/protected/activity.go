package protected

import "net/http"

// @Routes /
// @Access PROTECTED
// @Exposure EXTERNAL
type ActivityController interface {
	// @Capability audit.search
	// @TargetScope TENANT
	// @RequireActor true
	// @POST /search
	Search(writer http.ResponseWriter, request *http.Request)
}
