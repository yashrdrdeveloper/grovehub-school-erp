package impl_test

import (
	"context"
	"testing"

	client "grovehub/services/infrastructure/client/messaging"
	serviceimpl "grovehub/services/infrastructure/internal/app/services/replaysource/operations/published/impl"
)

func TestPublishedRejectsMissingRepository(t *testing.T) {
	operation := serviceimpl.New(nil)
	_, err := operation.Published(context.Background(), "10000000-0000-4000-8000-000000000001", "tenant", "event")
	if err != client.ErrReplayUnavailable {
		t.Fatalf("expected replay unavailable, got %v", err)
	}
}
