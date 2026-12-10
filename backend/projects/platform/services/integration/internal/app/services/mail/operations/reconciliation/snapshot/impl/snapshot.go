package impl

import (
	"context"
	"errors"
	"gorm.io/gorm"
	coredb "grovehub/libs/core/database"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	mailconstants "grovehub/services/integration/internal/app/services/mail/constants"
	"grovehub/services/integration/internal/app/services/mail/operations/reconciliation"
	"time"
)

func New(db *gorm.DB) reconciliation.Snapshot {
	return func(ctx context.Context, read func(context.Context, time.Time) error) error {
		if db == nil {
			return errors.New(errorconstants.ReconciliationDatabaseUnavailableMessage)
		}
		return coredb.RunTransaction(coredb.DetachedContext(ctx), db, func(txCtx context.Context) error {
			tx := coredb.TransactionDB(txCtx, db)
			if err := tx.Exec(mailconstants.ReadOnlyRepeatableRead).Error; err != nil {
				return err
			}
			var now time.Time
			if err := tx.Raw(mailconstants.CurrentDatabaseTime).Row().Scan(&now); err != nil {
				return err
			}
			return read(txCtx, now)
		})
	}
}
