package impl

import (
	"context"
	"errors"
	"time"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	errorconstants "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/invitation/constants/query"
)

func (repository *Repository) Delivered(ctx context.Context, invitationID string) (entity.Invitation, error) {
	now := time.Now().UTC()
	return repository.transition(ctx, invitationID, 0, query.Delivered, now, invitationID)
}

func (repository *Repository) Retry(ctx context.Context, invitationID string, nextAttempt time.Time) (entity.Invitation, error) {
	return repository.transition(ctx, invitationID, 0, query.Retry, nextAttempt, invitationID)
}

func (repository *Repository) Suppress(ctx context.Context, invitation entity.Invitation, reason string) (entity.Invitation, error) {
	now := time.Now().UTC()
	return repository.transition(ctx, invitation.ID, invitation.Attempts, query.Suppress, now, reason, invitation.ID, invitation.Attempts)
}

func (repository *Repository) transition(ctx context.Context, id string, attempt int, statement string, args ...any) (entity.Invitation, error) {
	if !repository.available(ctx) {
		return entity.Invitation{}, coredatabase.ErrMissingDatabase
	}
	var entry entity.Invitation
	err := coredatabase.RunTransaction(ctx, repository.db, func(tx context.Context) error {
		result := coredatabase.TransactionDB(tx, repository.db).Raw(statement, args...).Scan(&entry)
		if result.Error != nil {
			return result.Error
		}
		if utils.IsEmpty(entry.ID) {
			return errors.New(errorconstants.InvitationTransitionLostOwnershipMessage)
		}
		if utils.IsNotEqual(entry.ID, id) || (attempt > 0 && entry.Attempts != attempt) {
			return errors.New(errorconstants.InvitationTransitionIdentityMismatchMessage)
		}
		return nil
	})
	return entry, err
}
