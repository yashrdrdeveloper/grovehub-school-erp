package impl_test

import (
	"context"
	serviceimpl "grovehub/services/registry/internal/app/services/workload/operations/revokekey/impl"
	"testing"
)

func TestRevokeKeyRejectsNilOperation(t *testing.T) {
	var operation *serviceimpl.RevokeKeyOperation
	if err := operation.RevokeKey(context.Background(), "workload", "key"); err == nil {
		t.Fatal("RevokeKey accepted a nil operation")
	}
}
