package impl_test

import (
	"context"
	serviceimpl "grovehub/services/integration/internal/app/services/connection/operations/disconnect/impl"
	"testing"
)

func TestDisconnectRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.DisconnectOperation{}
	if _, err := operation.Disconnect(context.Background(), "tenant", "connection"); err == nil {
		t.Fatal("Disconnect accepted a missing strategy")
	}
}
