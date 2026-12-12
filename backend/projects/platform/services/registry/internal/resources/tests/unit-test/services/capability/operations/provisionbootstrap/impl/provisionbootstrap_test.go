package impl_test

import (
	"context"
	"testing"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	serviceimpl "grovehub/services/registry/internal/app/services/capability/operations/provisionbootstrap/impl"
)

func TestProvisionBootstrapRejectsMissingStrategy(t *testing.T) {
	if err := (&serviceimpl.ProvisionBootstrapOperation{}).ProvisionBootstrap(context.Background(), []platformbootstrap.CapabilityDefinition{}); err == nil {
		t.Fatal("ProvisionBootstrap accepted a missing strategy")
	}
}
