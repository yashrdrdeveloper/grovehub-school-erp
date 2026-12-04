package impl

import (
	"context"

	coredatabase "grovehub/libs/core/database"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
)

func (repository *Repository) Queue(ctx context.Context, invitation entity.Invitation) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}

	return coredatabase.RunTransaction(ctx, repository.db, func(tx context.Context) error {
		if err := coredatabase.TransactionDB(tx, repository.db).Create(&invitation).Error; err != nil {
			return err
		}
		return repository.record(tx, invitation, eventconstants.Queued, "", nil, invitation.CreatedAt)
	})
}
