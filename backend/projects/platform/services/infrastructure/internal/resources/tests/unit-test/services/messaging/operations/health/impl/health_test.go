package impl_test

import (
	"context"
	serviceimpl "grovehub/services/infrastructure/internal/app/services/messaging/operations/health/impl"
	"testing"
)

func TestHealthRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.HealthOperation{}
	if err := operation.Health(context.Background()); err == nil {
		t.Fatal("Health accepted a missing strategy")
	}
}
