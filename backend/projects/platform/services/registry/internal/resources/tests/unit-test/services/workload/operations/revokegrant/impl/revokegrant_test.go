package impl_test

import (
	"context"
	serviceimpl "grovehub/services/registry/internal/app/services/workload/operations/revokegrant/impl"
	"testing"
)

func TestRevokeGrantRejectsNilOperation(t *testing.T) {
	var operation *serviceimpl.RevokeGrantOperation
	if err := operation.RevokeGrant(context.Background(), "workload", "grant"); err == nil {
		t.Fatal("RevokeGrant accepted a nil operation")
	}
}
