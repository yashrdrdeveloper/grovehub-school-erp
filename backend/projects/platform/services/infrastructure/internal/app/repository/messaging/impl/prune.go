package impl

import (
	"context"
	"time"

	messagingconstants "grovehub/services/infrastructure/internal/app/constants/domain"
	errorcode "grovehub/services/infrastructure/internal/app/constants/error"
	"grovehub/services/infrastructure/internal/app/entity"
	repositoryquery "grovehub/services/infrastructure/internal/app/repository/messaging/constants/query"
)

// PruneSent deletes only successfully published records older than the
// configured retention time, in bounded batches to avoid long table locks.
func (store *messagingRepository) PruneSent(ctx context.Context, olderThan time.Time, limit int) (int64, error) {
	if store.db == nil {
		return 0, errorcode.ErrInvalidStore
	}
	if limit <= 0 {
		return 0, nil
	}
	table := entity.Messaging{}.TableName()
	ids := store.db.WithContext(ctx).Table(table).Select(repositoryquery.SentEventProjection).
		Where(repositoryquery.SentEventAgeCondition, messagingconstants.MessagingSent, olderThan).
		Order(repositoryquery.SentEventOrder).Limit(limit)
	result := store.db.WithContext(ctx).Table(table).Where(repositoryquery.DeleteSentIdentityCondition, ids).
		Where(repositoryquery.SentEventAgeCondition, messagingconstants.MessagingSent, olderThan).
		Delete(&entity.Messaging{})
	return result.RowsAffected, result.Error
}
