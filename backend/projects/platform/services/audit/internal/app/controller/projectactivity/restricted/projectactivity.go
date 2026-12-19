package restricted

import "net/http"

// @Routes /projects/{projectId}/activities
// @Access RESTRICTED
// @Exposure INTERNAL
type ProjectActivityController interface {
	// @Capability audit.project-activity.write
	// @TargetScope PROJECT
	// @TargetProject projectId
	// @RequireWorkload true
	// @POST /
	Write(writer http.ResponseWriter, request *http.Request)

	// @Capability audit.project-activity.read
	// @TargetScope PROJECT
	// @TargetProject projectId
	// @RequireWorkload true
	// @POST /search
	Search(writer http.ResponseWriter, request *http.Request)
}
