package restricted

import "net/http"

// @Routes /projects/{projectId}/activities
// @Access RESTRICTED
// @Exposure INTERNAL
type ProjectActivityController interface {
	// @POST /
	Write(writer http.ResponseWriter, request *http.Request)

	// @POST /search
	Search(writer http.ResponseWriter, request *http.Request)
}
