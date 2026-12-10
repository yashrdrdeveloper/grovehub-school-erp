package impl

import (
	"context"
	"errors"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"time"

	connectionconstants "grovehub/services/integration/internal/app/constants/domain"
	providerconstants "grovehub/services/integration/internal/app/constants/provider"
	"grovehub/services/integration/internal/app/entity"
	constants "grovehub/services/integration/internal/app/repository/webhooksubscription/constants"
	queries "grovehub/services/integration/internal/app/repository/webhooksubscription/constants/query"
)

func (r *WatchRepository) ExpiringWatches(ctx context.Context, before time.Time) ([]entity.Connection, error) {
	return r.ExpiringWatchesAfter(ctx, before, "", constants.MaxPageSize)
}

// ExpiringWatchesAfter filters eligible connections before applying LIMIT.
func (r *WatchRepository) ExpiringWatchesAfter(ctx context.Context, before time.Time, after string, limit int) ([]entity.Connection, error) {
	if err := authorizeRenewal(ctx); err != nil {
		return nil, err
	}
	if limit < 1 || limit > constants.MaxPageSize {
		return nil, errors.New(errorconstants.InvalidWatchPageSizeMessage)
	}
	rows := make([]entity.Connection, 0, limit)
	query := r.db.WithContext(ctx).
		Table(queries.ConnectionTable).
		Select(queries.ConnectionColumns).
		Joins(queries.SubscriptionJoin).
		Where(queries.ExpiringActive, providerconstants.Gmail, connectionconstants.Active,
			connectionconstants.GmailMailboxResource, connectionconstants.Active, before)
	if after != "" {
		query = query.Where(queries.AfterConnection, after)
	}
	err := query.Order(queries.ConnectionOrder).Limit(limit).Find(&rows).Error
	return rows, err
}
