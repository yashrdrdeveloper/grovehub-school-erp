package bootstrap_test

import (
	"testing"

	infrastructure "grovehub/services/infrastructure"
	"grovehub/services/infrastructure/bootstrap"
)

func TestBootstrapFacade(t *testing.T) {
	if bootstrap.New() == nil || infrastructure.Bootstrap() == nil {
		t.Fatal("Bootstrap returned a nil service contract")
	}
	if bootstrap.NewReplaySource(nil) == nil {
		t.Fatal("NewReplaySource returned a nil source")
	}
}
