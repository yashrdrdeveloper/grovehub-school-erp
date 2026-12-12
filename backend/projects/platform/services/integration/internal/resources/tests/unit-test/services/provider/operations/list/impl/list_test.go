package impl_test

import (
	"context"
	serviceimpl "grovehub/services/integration/internal/app/services/provider/operations/list/impl"
	"testing"
)

func TestProvidersReturnsEmptyWithoutStrategy(t *testing.T) {
	operation := &serviceimpl.ListOperation{}
	if providers := operation.Providers(context.Background()); providers != nil {
		t.Fatalf("Providers without strategy = %v, want nil", providers)
	}
}
