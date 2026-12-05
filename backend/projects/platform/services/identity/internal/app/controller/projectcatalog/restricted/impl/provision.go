package impl

import (
	"net/http"

	"grovehub/services/identity/client/projectcatalog"
)

func (controller *Controller) Provision(w http.ResponseWriter, r *http.Request) {
	catalogHandler(w, r, projectcatalog.ProvisionPath, projectcatalog.ProvisionCapability, controller.provisioner, func(r *http.Request, request projectcatalog.ProvisionRequest) (projectcatalog.ProvisionResult, error) {
		return controller.provisioner.Provision(r.Context(), request)
	})
}
