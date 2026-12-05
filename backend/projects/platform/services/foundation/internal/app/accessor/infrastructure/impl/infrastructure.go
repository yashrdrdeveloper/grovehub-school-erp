package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/foundation/internal/app/accessor/infrastructure"
	foundationevents "grovehub/services/foundation/internal/app/constants/events"
	"grovehub/services/infrastructure/client/messaging"
)

var _ infrastructure.EventStore = sourceBoundStore{}

type sourceBoundStore struct{ store messaging.EventStore }

func NewEventStore(store messaging.EventStore) infrastructure.EventStore {
	if utils.IsNull(store) {
		return nil
	}
	return sourceBoundStore{store: messaging.BindEventSource(store, foundationevents.Source)}
}

func (s sourceBoundStore) Enqueue(ctx context.Context, event infrastructure.Event) error {
	return s.store.Enqueue(ctx, event)
}
