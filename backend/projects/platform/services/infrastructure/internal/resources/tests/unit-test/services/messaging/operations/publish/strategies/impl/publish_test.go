package impl_test

import (
	"context"
	"testing"

	client "grovehub/services/infrastructure/client/messaging"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	serviceimpl "grovehub/services/infrastructure/internal/app/services/messaging/operations/publish/strategies/impl"
)

type nilEventStore struct{}

func (*nilEventStore) Enqueue(context.Context, client.Event) error { return nil }

func TestPublishWithOptionsRejectsTypedNilEventStore(t *testing.T) {
	var store *nilEventStore
	strategy := serviceimpl.New(nil, store)
	err := strategy.PublishWithOptions(context.Background(), "events", []byte("{}"), nil, client.PublishOptions{Persist: true})
	if err != errorcode.ErrInvalidStore {
		t.Fatalf("expected invalid store error, got %v", err)
	}
}
