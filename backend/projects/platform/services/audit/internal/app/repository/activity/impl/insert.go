package impl

import (
	"context"
	"time"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/activity"
)

func (repository *Repository) Insert(ctx context.Context, entry entity.Activity) error {
	if utils.IsInvalidUUID(entry.ProjectID) || utils.IsEmpty(entry.TenantID) {
		return activity.ErrConflict
	}
	return coredatabase.RunTransaction(ctx, repository.db, func(tx context.Context) error {
		db := coredatabase.TransactionDB(tx, repository.db)
		entry.IngestedAt = time.Now().UTC()
		if err := repository.persistActivity(db, entry); err != nil {
			return err
		}
		return repository.reserveReceipt(db, entry)
	})
}
