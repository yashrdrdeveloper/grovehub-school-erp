package prepare

import (
	"grovehub/services/identity/client/projectcatalog"
	validation "grovehub/services/identity/internal/app/validators/projectcatalog"
)

func Provision(projectID string, request projectcatalog.ProvisionRequest) (projectcatalog.ProvisionRequest, error) {
	return validation.Provision(projectID, request)
}
