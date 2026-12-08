package impl

import (
	"context"
	"time"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	queries "grovehub/services/identity/internal/app/repository/invitation/constants"
)

func (repository *Repository) Claim(ctx context.Context, now time.Time) (entity.Invitation, bool, error) {
	if !repository.available(ctx) {
		return entity.Invitation{}, false, coredatabase.ErrMissingDatabase
	}

	var invitation entity.Invitation
	err := coredatabase.RunTransaction(ctx, repository.db, func(tx context.Context) error {
		result := coredatabase.TransactionDB(tx, repository.db).Raw(queries.Claim, now.Add(queries.ClaimLeaseDuration), now, now).Scan(&invitation)

		if result.Error != nil || utils.IsEmpty(invitation.ID) {
			return result.Error
		}
		return repository.record(tx, invitation, eventconstants.Claimed, "", nil, now)
	})
	if err != nil {
		return entity.Invitation{}, false, err
	}
	return invitation, utils.IsNotEmpty(invitation.ID), nil
}

// LockClaim fences a worker whose lease expired while waiting for tenant authority.
func (repository *Repository) LockClaim(ctx context.Context, invitation entity.Invitation, now time.Time) (bool, error) {
	if !repository.available(ctx) {
		return false, coredatabase.ErrMissingDatabase
	}

	if !coredatabase.TransactionActive(ctx) {
		return false, coredatabase.ErrMissingDatabase
	}
	var row struct{ ID string }
	result := coredatabase.TransactionDB(ctx, repository.db).Raw(queries.LockClaim, invitation.ID, invitation.Attempts, now).Scan(&row)
	return utils.IsNotEmpty(row.ID), result.Error
}
