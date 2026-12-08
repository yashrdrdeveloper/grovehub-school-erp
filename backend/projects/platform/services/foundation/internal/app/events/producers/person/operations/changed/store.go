package changed

import (
	"context"
	"errors"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/foundation/internal/app/accessor/infrastructure"
	eventconstants "grovehub/services/foundation/internal/app/constants/events"
)

var ErrTransactionRequired = errors.New(eventconstants.TransactionRequiredErrorMessage)

type transactionalStore struct {
	store infrastructure.EventStore
}

var _ infrastructure.EventStore = (*transactionalStore)(nil)

// NewTransactionalStore prevents production publication outside the mutation's
// context-bound transaction; Infrastructure still owns the durable outbox.
func NewTransactionalStore(store infrastructure.EventStore) infrastructure.EventStore {
	return &transactionalStore{store: store}
}

func (store *transactionalStore) Enqueue(ctx context.Context, event infrastructure.Event) error {
	if utils.IsNull(ctx) || ctx.Err() != nil || utils.IsNull(store.store) || !coredatabase.TransactionActive(ctx) {
		return ErrTransactionRequired
	}
	return store.store.Enqueue(ctx, event)
}
