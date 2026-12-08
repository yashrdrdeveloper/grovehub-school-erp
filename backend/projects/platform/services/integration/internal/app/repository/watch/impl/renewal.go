package impl

import (
	"context"
	"errors"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"time"

	connectionconstants "grovehub/services/integration/internal/app/constants/domain"
	providerconstants "grovehub/services/integration/internal/app/constants/provider"
	"grovehub/services/integration/internal/app/entity"
	"grovehub/services/integration/internal/app/repository/watch/constants"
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
		Table(constants.ConnectionTable).
		Select(constants.ConnectionColumns).
		Joins(constants.SubscriptionJoin).
		Where(constants.ExpiringActive, providerconstants.Gmail, connectionconstants.Active,
			connectionconstants.GmailMailboxResource, connectionconstants.Active, before)
	if after != "" {
		query = query.Where(constants.AfterConnection, after)
	}
	err := query.Order(constants.ConnectionOrder).Limit(limit).Find(&rows).Error
	return rows, err
}
