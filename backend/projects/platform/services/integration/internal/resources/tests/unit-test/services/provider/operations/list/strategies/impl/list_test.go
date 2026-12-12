package impl_test

import (
	"context"
	serviceimpl "grovehub/services/integration/internal/app/services/provider/operations/list/strategies/impl"
	"testing"
)

func TestListProvidersReturnsNilWithoutRegistry(t *testing.T) {
	if providers := serviceimpl.New(nil).Execute(context.Background()); providers != nil {
		t.Fatalf("providers without registry = %v, want nil", providers)
	}
}
