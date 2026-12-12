package impl_test

import (
	"context"
	serviceimpl "grovehub/services/integration/internal/app/services/provider/operations/get/impl"
	"testing"
)

func TestProviderGetRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.GetOperation{}
	if _, err := operation.Provider(context.Background(), "gmail"); err == nil {
		t.Fatal("Provider accepted a missing strategy")
	}
}
