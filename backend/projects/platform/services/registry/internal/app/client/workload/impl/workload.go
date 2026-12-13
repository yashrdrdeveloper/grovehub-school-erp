package impl

import (
	"net/http"

	"grovehub/services/registry/internal/app/client/workload"
)

type workloadClient struct {
	handler http.Handler
}

// New constructs an annotation-generated client. The supplied handler must
// attach a workload credential for each request before dispatching to Registry.
func NewWorkloadClient(handler http.Handler) workload.Client {
	return &workloadClient{handler: handler}
}
