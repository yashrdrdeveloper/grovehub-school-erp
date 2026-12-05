package impl

import (
	"net/http"

	"grovehub/services/identity/client/projectcatalog"
)

func (controller *Controller) Activate(w http.ResponseWriter, r *http.Request) {
	catalogHandler(w, r, projectcatalog.ActivationPath, projectcatalog.ActivationCapability, controller.lifecycle, func(r *http.Request, request projectcatalog.ActivationRequest) (projectcatalog.ActivationResult, error) {
		return controller.lifecycle.Activate(r.Context(), request)
	})
}

func (controller *Controller) SetEntitlement(w http.ResponseWriter, r *http.Request) {
	catalogHandler(w, r, projectcatalog.EntitlementPath, projectcatalog.EntitlementCapability, controller.lifecycle, func(r *http.Request, request projectcatalog.EntitlementRequest) (projectcatalog.EntitlementResult, error) {
		return controller.lifecycle.SetEntitlement(r.Context(), request)
	})
}
