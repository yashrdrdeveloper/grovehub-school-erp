package impl_test

import (
	"context"
	serviceimpl "grovehub/services/registry/internal/app/services/project/operations/get/impl"
	"testing"
)

func TestGetRejectsNilOperation(t *testing.T) {
	var operation *serviceimpl.GetOperation
	if _, err := operation.Get(context.Background(), "project"); err == nil {
		t.Fatal("nil operation returned no error")
	}
}
