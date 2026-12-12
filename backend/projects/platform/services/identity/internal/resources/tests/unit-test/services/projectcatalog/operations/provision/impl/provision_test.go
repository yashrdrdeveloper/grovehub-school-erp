package impl_test

import (
	"context"
	"testing"

	request "grovehub/services/identity/client/projectcatalog"
	provision "grovehub/services/identity/internal/app/services/projectcatalog/operations/provision/impl"
)

func TestProvisionRejectsMissingDependencies(t *testing.T) {
	operation := provision.NewProvisioner(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if _, err := operation.Provision(context.Background(), request.ProvisionRequest{}); err == nil {
		t.Fatal("Provision accepted missing dependencies")
	}
}
