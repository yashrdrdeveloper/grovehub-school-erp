package bootstrap_test

import (
	"testing"

	"grovehub/services/integration"
)

func TestBootstrapFacade(t *testing.T) {
	if integration.Bootstrap() == nil {
		t.Fatal("Bootstrap returned a nil service contract")
	}
}
