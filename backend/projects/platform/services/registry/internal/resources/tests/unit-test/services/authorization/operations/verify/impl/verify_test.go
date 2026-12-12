package impl_test

import (
	"context"
	"testing"

	coreauthorization "grovehub/libs/platform/authorization"
	"grovehub/libs/platform/scope"
	serviceimpl "grovehub/services/registry/internal/app/services/authorization/operations/verify/impl"
)

func TestVerifyRejectsMissingStrategy(t *testing.T) {
	if _, err := (&serviceimpl.VerifyOperation{}).Verify(context.Background(), coreauthorization.Request{}); err != scope.ErrDenied {
		t.Fatalf("expected denied error, got %v", err)
	}
}
