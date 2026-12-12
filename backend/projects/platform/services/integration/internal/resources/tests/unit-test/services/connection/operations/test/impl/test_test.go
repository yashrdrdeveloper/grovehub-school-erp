package impl_test

import (
	"context"
	serviceimpl "grovehub/services/integration/internal/app/services/connection/operations/test/impl"
	"testing"
)

func TestTestOperationRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.TestOperation{}
	if _, err := operation.RunTest(context.Background(), "tenant", "connection", "outbound"); err == nil {
		t.Fatal("RunTest accepted a missing strategy")
	}
	if _, err := operation.ListTests(context.Background(), "tenant", "connection"); err == nil {
		t.Fatal("ListTests accepted a missing strategy")
	}
}
