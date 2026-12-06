package bootstrap_test

import (
	"context"
	"testing"

	"grovehub/libs/platform/bootstrap"
	registrybootstrap "grovehub/services/registry/bootstrap"
)

func TestBootstrap(t *testing.T) {
	service := registrybootstrap.Operator()
	migration := service.Migration()
	if service.Name() != "registry" || migration.Target != bootstrap.BusinessDatabase || migration.Run == nil {
		t.Fatal("invalid registry bootstrap")
	}
	if err := migration.Run(context.Background(), nil); err == nil {
		t.Fatal("nil migration database accepted")
	}
}
