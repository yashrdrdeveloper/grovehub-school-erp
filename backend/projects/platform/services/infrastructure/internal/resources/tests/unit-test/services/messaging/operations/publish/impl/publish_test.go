package impl_test

import (
	"context"
	"testing"

	client "grovehub/services/infrastructure/client/messaging"
	serviceimpl "grovehub/services/infrastructure/internal/app/services/messaging/operations/publish/impl"
)

func TestPublishRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.PublishOperation{}
	if err := operation.Publish(context.Background(), "events", []byte("{}"), nil); err == nil {
		t.Fatal("Publish accepted a missing strategy")
	}
	if err := operation.PublishWithOptions(context.Background(), "events", []byte("{}"), nil, client.PublishOptions{}); err == nil {
		t.Fatal("PublishWithOptions accepted a missing strategy")
	}
}
