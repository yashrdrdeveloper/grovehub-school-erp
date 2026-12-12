package impl_test

import (
	"context"
	serviceimpl "grovehub/services/infrastructure/internal/app/services/messaging/operations/consume/impl"
	"testing"
)

func TestConsumeRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.ConsumeOperation{}
	if err := operation.Consume(context.Background(), "events", nil); err == nil {
		t.Fatal("Consume accepted a missing strategy")
	}
}
