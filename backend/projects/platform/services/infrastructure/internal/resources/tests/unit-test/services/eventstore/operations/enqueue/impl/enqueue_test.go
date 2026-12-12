package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
	serviceimpl "grovehub/services/infrastructure/internal/app/services/eventstore/operations/enqueue/impl"
)

func TestEnqueueRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.EnqueueOperation{}
	if err := operation.Enqueue(context.Background(), dto.Event{}); err == nil {
		t.Fatal("Enqueue accepted a missing strategy")
	}
}
