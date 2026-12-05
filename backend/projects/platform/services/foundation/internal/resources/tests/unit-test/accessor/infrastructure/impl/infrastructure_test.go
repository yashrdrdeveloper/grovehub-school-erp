package impl_test

import (
	"context"
	"errors"
	"testing"

	accessor "grovehub/services/foundation/internal/app/accessor/infrastructure"
	accessorimpl "grovehub/services/foundation/internal/app/accessor/infrastructure/impl"
	messaging "grovehub/services/infrastructure/client/messaging"
)

type store struct {
	event messaging.Event
	err   error
}

func (s *store) Enqueue(_ context.Context, event messaging.Event) error {
	s.event = event
	return s.err
}

func TestNewEventStoreForwardsEventAndError(t *testing.T) {
	wantErr := errors.New("outbox failed")
	underlying := &store{err: wantErr}
	wrapped := accessorimpl.NewEventStore(underlying)
	want := accessor.Event{EventID: "event-1", Topic: "person.changed", Payload: []byte(`{"id":"p1"}`)}

	if err := wrapped.Enqueue(context.Background(), want); !errors.Is(err, wantErr) {
		t.Fatalf("Enqueue() error = %v, want %v", err, wantErr)
	}
	if underlying.event.EventID != want.EventID || underlying.event.Topic != want.Topic || string(underlying.event.Payload) != string(want.Payload) {
		t.Fatalf("Enqueue() event = %#v, want %#v", underlying.event, want)
	}
}
