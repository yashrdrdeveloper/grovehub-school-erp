package impl_test

import (
	"context"
	"errors"
	"testing"

	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	serviceimpl "grovehub/services/integration/internal/app/services/provider/operations/get/strategies/impl"
)

func TestGetProviderRejectsMissingRegistry(t *testing.T) {
	_, err := serviceimpl.New(nil, nil, nil).Execute(context.Background(), "gmail")
	if !errors.Is(err, providerhelpers.ErrProviderUnavailable) {
		t.Fatalf("expected provider unavailable, got %v", err)
	}
}
