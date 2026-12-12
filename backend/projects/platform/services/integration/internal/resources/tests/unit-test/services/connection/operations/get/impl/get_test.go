package impl_test

import (
	"context"
	serviceimpl "grovehub/services/integration/internal/app/services/connection/operations/get/impl"
	"testing"
)

func TestGetRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.GetOperation{}
	if _, err := operation.Get(context.Background(), "tenant", "connection"); err == nil {
		t.Fatal("Get accepted a missing strategy")
	}
}
