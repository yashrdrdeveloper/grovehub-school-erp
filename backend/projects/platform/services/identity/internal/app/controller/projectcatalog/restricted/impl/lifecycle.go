package impl

import (
	"net/http"

	"grovehub/services/identity/client/projectcatalog"
)

func NewActivation(client projectcatalog.Lifecycle) http.Handler {
	return catalogHandler(projectcatalog.ActivationPath, projectcatalog.ActivationCapability, client, func(r *http.Request, request projectcatalog.ActivationRequest) (projectcatalog.ActivationResult, error) {
		return client.Activate(r.Context(), request)
	})
}

func NewEntitlement(client projectcatalog.Lifecycle) http.Handler {
	return catalogHandler(projectcatalog.EntitlementPath, projectcatalog.EntitlementCapability, client, func(r *http.Request, request projectcatalog.EntitlementRequest) (projectcatalog.EntitlementResult, error) {
		return client.SetEntitlement(r.Context(), request)
	})
}
