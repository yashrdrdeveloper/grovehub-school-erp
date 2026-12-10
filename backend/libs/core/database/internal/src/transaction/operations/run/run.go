package run

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"grovehub/libs/core/database/internal/src/transaction/helpers"
	"grovehub/libs/core/database/internal/src/transaction/operations/active"
	"grovehub/libs/core/database/internal/src/transaction/operations/resolve"
)

var ErrMissingDatabase = errors.New("transaction database is nil")
var ErrForeignTransaction = resolve.ErrForeignTransaction

// Run joins an existing transaction or starts a new one. Callbacks are
// executed only after successful commit; rollback discards them.
func Run(ctx context.Context, db *gorm.DB, operation func(context.Context) error) error {
	if db == nil {
		return ErrMissingDatabase
	}

	if active.Active(ctx) {
		if state, ok := helpers.FromContext(ctx); ok && !state.OwnsDatabase(db) {
			return resolve.ErrForeignTransaction
		}
		return operation(ctx)
	}

	var state *helpers.State

	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		transactionContext, boundState := helpers.Bind(ctx, db, tx)
		state = boundState

		return operation(transactionContext)
	})
	if err != nil {
		return err
	}

	state.PublishCallbacks()

	return nil
}
