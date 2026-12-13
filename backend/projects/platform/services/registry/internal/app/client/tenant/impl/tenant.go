package impl

import (
	"net/http"

	"grovehub/services/registry/internal/app/client/tenant"
)

type tenantClient struct {
	handler http.Handler
}

// New constructs an annotation-generated client. The supplied handler must
// attach a workload credential for each request before dispatching to Registry.
func NewTenantClient(handler http.Handler) tenant.Client {
	return &tenantClient{handler: handler}
}
