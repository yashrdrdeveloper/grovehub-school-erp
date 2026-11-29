package restricted

import "net/http"

// @Routes /projects/{projectId}/activities
type ProjectActivityController interface {
	// @POST /
	Write(writer http.ResponseWriter, request *http.Request)

	// @POST /search
	Search(writer http.ResponseWriter, request *http.Request)
}
