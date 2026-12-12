package bootstrap_test

import (
	"testing"

	"grovehub/services/foundation"
)

func TestBootstrapFacade(t *testing.T) {
	if foundation.Bootstrap() == nil {
		t.Fatal("Bootstrap returned a nil service contract")
	}
}
