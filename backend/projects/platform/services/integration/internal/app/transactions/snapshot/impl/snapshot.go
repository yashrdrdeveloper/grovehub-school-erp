package impl

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	coredb "grovehub/libs/core/database"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"grovehub/services/integration/internal/app/transactions/snapshot"
	"grovehub/services/integration/internal/app/transactions/snapshot/constants/query"
)

type readOnly struct{ db *gorm.DB }

var _ snapshot.ReadOnly = (*readOnly)(nil)

func New(db *gorm.DB) snapshot.ReadOnly { return &readOnly{db: db} }

func (s *readOnly) Run(ctx context.Context, read func(context.Context, time.Time) error) error {
	if s == nil || s.db == nil {
		return errors.New(errorconstants.ReconciliationDatabaseUnavailableMessage)
	}
	return coredb.RunTransaction(coredb.DetachedContext(ctx), s.db, func(txCtx context.Context) error {
		tx := coredb.TransactionDB(txCtx, s.db)
		if err := tx.Exec(query.ReadOnlyRepeatableRead).Error; err != nil {
			return err
		}
		var now time.Time
		if err := tx.Raw(query.CurrentDatabaseTime).Row().Scan(&now); err != nil {
			return err
		}
		return read(txCtx, now)
	})
}
