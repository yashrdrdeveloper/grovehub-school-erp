package impl

import (
	"net/http"

	"grovehub/services/identity/client/projectcatalog"
)

func NewProvision(client projectcatalog.Provisioner) http.Handler {
	return catalogHandler(projectcatalog.ProvisionPath, projectcatalog.ProvisionCapability, client, func(r *http.Request, request projectcatalog.ProvisionRequest) (projectcatalog.ProvisionResult, error) {
		return client.Provision(r.Context(), request)
	})
}
