package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/accessor/infrastructure"
	identityevents "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/infrastructure/client/messaging"
)

type sourceBoundStore struct{ store messaging.EventStore }

var _ infrastructure.EventStore = sourceBoundStore{}

func NewEventStore(store messaging.EventStore) infrastructure.EventStore {
	if utils.IsNull(store) {
		return nil
	}
	return sourceBoundStore{store: messaging.BindEventSource(store, identityevents.Source)}
}

func (s sourceBoundStore) Enqueue(ctx context.Context, event infrastructure.Event) error {
	return s.store.Enqueue(ctx, event)
}
