package bootstrap_test

import (
	"testing"

	"grovehub/services/infrastructure"
)

func TestBootstrapFacade(t *testing.T) {
	if infrastructure.Bootstrap() == nil {
		t.Fatal("Bootstrap returned a nil service contract")
	}
}
