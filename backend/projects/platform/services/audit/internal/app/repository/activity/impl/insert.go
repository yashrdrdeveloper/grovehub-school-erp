package impl

import (
	"context"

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
		return repository.persistActivity(db, entry)
	})
}
