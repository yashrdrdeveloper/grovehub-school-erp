package provision

import (
	"context"
	"grovehub/services/identity/client/projectcatalog"
)

type BootstrapProvisioner interface {
	Provision(context.Context, projectcatalog.ProvisionRequest) (projectcatalog.ProvisionResult, error)
}
