package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/infrastructure/client/messaging"
	"grovehub/services/integration/internal/app/accessor/infrastructure"
	integrationevents "grovehub/services/integration/internal/app/constants/events"
)

type sourceBoundStore struct{ store messaging.EventStore }
type publisher struct{ client messaging.Publisher }

var _ infrastructure.EventStore = sourceBoundStore{}

func NewEventStore(store messaging.EventStore) infrastructure.EventStore {
	if utils.IsNull(store) {
		return nil
	}
	return sourceBoundStore{store: messaging.BindEventSource(store, integrationevents.Source)}
}

func NewPublisher(client messaging.Publisher) infrastructure.Publisher {
	if utils.IsNull(client) {
		return nil
	}
	return publisher{client: client}
}

func (p publisher) Publish(ctx context.Context, topic string, payload []byte, metadata map[string]string) error {
	return p.client.Publish(ctx, topic, payload, metadata)
}

func (s sourceBoundStore) Enqueue(ctx context.Context, event infrastructure.Event) error {
	return s.store.Enqueue(ctx, event)
}
