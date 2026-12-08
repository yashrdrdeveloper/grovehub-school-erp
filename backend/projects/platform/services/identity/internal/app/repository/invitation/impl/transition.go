package impl

import (
	"context"
	"errors"
	errorconstants "grovehub/services/identity/internal/app/constants/error"
	"time"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	eventconstants "grovehub/services/identity/internal/app/constants/events"
	"grovehub/services/identity/internal/app/entity"
	queries "grovehub/services/identity/internal/app/repository/invitation/constants"
)

func (repository *Repository) Delivered(ctx context.Context, invitationID string) error {
	now := time.Now().UTC()
	return repository.transition(ctx, invitationID, 0, eventconstants.Delivered, "", nil, now,
		queries.Delivered, now, invitationID)
}

func (repository *Repository) Retry(ctx context.Context, invitationID string, nextAttempt time.Time) error {
	return repository.transition(ctx, invitationID, 0, eventconstants.RetryScheduled, eventconstants.ReasonDeliveryFailed, &nextAttempt, time.Now().UTC(),
		queries.Retry, nextAttempt, invitationID)
}

func (repository *Repository) Suppress(ctx context.Context, invitation entity.Invitation, reason string) error {
	now := time.Now().UTC()
	return repository.transition(ctx, invitation.ID, invitation.Attempts, eventconstants.Suppressed, reason, nil, now,
		queries.Suppress, now, reason, invitation.ID, invitation.Attempts)
}

func (repository *Repository) transition(ctx context.Context, id string, attempt int, operation string, reason string, next *time.Time, at time.Time, statement string, args ...any) error {
	if !repository.available(ctx) {
		return coredatabase.ErrMissingDatabase
	}

	return coredatabase.RunTransaction(ctx, repository.db, func(tx context.Context) error {
		var entry entity.Invitation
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
		return repository.record(tx, entry, operation, reason, next, at)
	})
}
