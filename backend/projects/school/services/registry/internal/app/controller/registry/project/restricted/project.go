// Package restricted exposes the restricted School Registry project API.
package restricted

import "net/http"

// @Routes /registry/projects
// @Access RESTRICTED
// @Exposure INTERNAL
type ProjectController interface {
	// @Capability registry.project.read
	// @TargetScope PROJECT
	// @TargetProject projectId
	// @RequireWorkload true
	// @GET /{projectId}
	Get(http.ResponseWriter, *http.Request)
	// @Capability registry.project.status
	// @TargetScope PROJECT
	// @TargetProject projectId
	// @RequireWorkload true
	// @PATCH /{projectId}/status
	ChangeStatus(http.ResponseWriter, *http.Request)
}
