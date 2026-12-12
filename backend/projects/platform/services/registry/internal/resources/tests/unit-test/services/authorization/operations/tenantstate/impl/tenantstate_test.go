package impl_test

import (
	"context"
	"testing"

	"grovehub/libs/platform/scope"
	serviceimpl "grovehub/services/registry/internal/app/services/authorization/operations/tenantstate/impl"
)

func TestTenantStateRejectsMissingOperationDependencies(t *testing.T) {
	if _, err := (&serviceimpl.TenantStateOperation{}).TenantState(context.Background(), "10000000-0000-4000-8000-000000000001", "20000000-0000-4000-8000-000000000001"); err != scope.ErrDenied {
		t.Fatalf("expected denied error, got %v", err)
	}
	var operation *serviceimpl.TenantStateOperation
	if _, err := operation.TenantState(context.Background(), "10000000-0000-4000-8000-000000000001", "20000000-0000-4000-8000-000000000001"); err != scope.ErrDenied {
		t.Fatalf("expected denied error, got %v", err)
	}
}
