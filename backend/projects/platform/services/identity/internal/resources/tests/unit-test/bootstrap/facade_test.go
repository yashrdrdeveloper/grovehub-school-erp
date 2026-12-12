package bootstrap_test

import (
	"testing"

	"grovehub/services/identity"
)

func TestBootstrapFacade(t *testing.T) {
	if identity.Bootstrap() == nil {
		t.Fatal("Bootstrap returned a nil service contract")
	}
}
