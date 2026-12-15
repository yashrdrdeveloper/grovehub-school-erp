package nats_test

import (
	"context"
	"errors"
	"testing"

	adapter "grovehub/services/infrastructure/internal/app/adapters/messaging/nats"
	config "grovehub/services/infrastructure/internal/app/config/messaging"
)

func TestConstructionRejectsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if result, err := adapter.New(ctx, config.Messaging{}); result != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("construction returned %v, %v", result, err)
	}
	if result, err := adapter.New(nil, config.Messaging{}); result != nil || err == nil {
		t.Fatalf("nil context returned %v, %v", result, err)
	}
}
