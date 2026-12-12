package impl_test

import (
	"context"
	"testing"

	"grovehub/libs/platform/scope"
	serviceimpl "grovehub/services/audit/internal/app/services/receipt/operations/get/impl"
)

func TestGetRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.GetOperation{}
	if _, err := operation.Get(context.Background(), scope.Target{}, "execution"); err == nil {
		t.Fatal("Get accepted a missing strategy")
	}
}
