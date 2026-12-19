package restricted

import "net/http"

// @Routes /projects
// @Access RESTRICTED
// @Exposure INTERNAL
type ProjectController interface {
	// @Capability registry.project.read
	// @TargetScope PROJECT
	// @TargetProject projectId
	// @RequireWorkload true
	// @GET /{projectId}
	Get(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.project.create
	// @TargetScope PLATFORM
	// @RequireWorkload true
	// @POST /
	Create(writer http.ResponseWriter, request *http.Request)

	// @Capability registry.project.status
	// @TargetScope PROJECT
	// @TargetProject projectId
	// @RequireWorkload true
	// @PATCH /{projectId}/status
	ChangeStatus(writer http.ResponseWriter, request *http.Request)
}
