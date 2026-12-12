package impl_test

import (
	"context"
	serviceimpl "grovehub/services/registry/internal/app/services/workload/operations/get/impl"
	"testing"
)

func TestGetRejectsNilOperation(t *testing.T) {
	var operation *serviceimpl.GetOperation
	if _, err := operation.Get(context.Background(), "workload"); err == nil {
		t.Fatal("nil operation returned no error")
	}
}
