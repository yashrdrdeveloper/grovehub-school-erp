package changed

import (
	"context"
	"errors"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	messagingclient "grovehub/services/infrastructure/client/messaging"
)

var ErrTransactionRequired = errors.New("foundation event publication requires an active transaction")

type transactionalStore struct {
	store messagingclient.EventStore
}

var _ messagingclient.EventStore = (*transactionalStore)(nil)

// NewTransactionalStore prevents production publication outside the mutation's
// context-bound transaction; Infrastructure still owns the durable outbox.
func NewTransactionalStore(store messagingclient.EventStore) messagingclient.EventStore {
	return &transactionalStore{store: store}
}

func (store *transactionalStore) Enqueue(ctx context.Context, event messagingclient.Event) error {
	if utils.IsNull(ctx) || ctx.Err() != nil || utils.IsNull(store.store) || !coredatabase.TransactionActive(ctx) {
		return ErrTransactionRequired
	}
	return store.store.Enqueue(ctx, event)
}
