package restricted

import "net/http"

// @Routes /projects
// @Access RESTRICTED
// @Exposure INTERNAL
type ProjectController interface {
	// @GET /{projectId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @POST /
	Create(writer http.ResponseWriter, request *http.Request)

	// @PATCH /{projectId}/status
	ChangeStatus(writer http.ResponseWriter, request *http.Request)
}
