package prepare

import (
	"grovehub/services/identity/client/projectcatalog"
	validation "grovehub/services/identity/internal/app/validators/projectcatalog"
)

func Activation(projectID string, request projectcatalog.ActivationRequest) (projectcatalog.ActivationRequest, error) {
	return validation.Activation(projectID, request)
}

func Entitlement(projectID string, request projectcatalog.EntitlementRequest) (projectcatalog.EntitlementRequest, error) {
	return validation.Entitlement(projectID, request)
}
