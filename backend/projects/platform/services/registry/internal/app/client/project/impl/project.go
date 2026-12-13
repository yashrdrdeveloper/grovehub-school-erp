package impl

import (
	"net/http"

	"grovehub/services/registry/internal/app/client/project"
)

type projectClient struct {
	handler http.Handler
}

// New constructs an annotation-generated client. The supplied handler must
// attach a workload credential for each request before dispatching to Registry.
func NewProjectClient(handler http.Handler) project.Client {
	return &projectClient{handler: handler}
}
