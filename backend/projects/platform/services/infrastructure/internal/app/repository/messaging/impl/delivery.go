package impl

import (
	"context"
	"errors"
	"time"

	messagingconstants "grovehub/services/infrastructure/internal/app/constants/domain"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	"grovehub/services/infrastructure/internal/app/entity"
	repositoryconstants "grovehub/services/infrastructure/internal/app/repository/messaging/constants"
	repositoryquery "grovehub/services/infrastructure/internal/app/repository/messaging/constants/query"
)

// finish fences off stale workers after a lease is reclaimed.
func (store *messagingRepository) finish(ctx context.Context, entry entity.Messaging, updates map[string]any) error {
	if store.db == nil {
		return errorcode.ErrInvalidStore
	}
	result := withIdentity(store.db.WithContext(ctx).Table(entity.Messaging{}.TableName()), entry).
		Where(repositoryquery.LeaseOwnershipCondition, messagingconstants.MessagingSending, entry.Attempts, time.Now().UTC()).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errors.New(repositoryconstants.LeaseLostMessage)
	}
	return nil
}

func (store *messagingRepository) MarkSent(ctx context.Context, entry entity.Messaging) error {
	return store.finish(ctx, entry, map[string]any{repositoryquery.StatusColumn: messagingconstants.MessagingSent, repositoryquery.LeaseUntilColumn: nil, repositoryquery.PublishedAtColumn: time.Now().UTC()})
}

func (store *messagingRepository) MarkRetry(ctx context.Context, entry entity.Messaging, next time.Time) error {
	return store.finish(ctx, entry, map[string]any{repositoryquery.StatusColumn: messagingconstants.MessagingPending, repositoryquery.LeaseUntilColumn: nil, repositoryquery.NextAttemptAtColumn: next})
}
