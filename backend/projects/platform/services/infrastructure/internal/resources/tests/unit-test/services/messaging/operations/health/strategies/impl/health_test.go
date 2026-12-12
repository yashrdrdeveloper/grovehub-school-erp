package impl_test

import (
	"context"
	serviceimpl "grovehub/services/infrastructure/internal/app/services/messaging/operations/health/strategies/impl"
	"testing"
)

func TestHealthRejectsMissingProvider(t *testing.T) {
	if err := serviceimpl.New(nil).Execute(context.Background()); err == nil {
		t.Fatal("Health accepted a missing provider")
	}
}
