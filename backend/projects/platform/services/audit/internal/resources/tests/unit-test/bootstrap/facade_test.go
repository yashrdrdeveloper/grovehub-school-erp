package bootstrap_test

import (
	"testing"

	"grovehub/services/audit"
)

func TestBootstrapFacade(t *testing.T) {
	if audit.Bootstrap() == nil {
		t.Fatal("Bootstrap returned a nil service contract")
	}
}
