package restricted

import "net/http"

// @Routes /projects
type ProjectController interface {
	// @GET /{projectId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @POST /
	Create(writer http.ResponseWriter, request *http.Request)

	// @PATCH /{projectId}/status
	ChangeStatus(writer http.ResponseWriter, request *http.Request)
}
