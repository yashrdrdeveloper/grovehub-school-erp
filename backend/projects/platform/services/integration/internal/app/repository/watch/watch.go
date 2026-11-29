package watch

import (
	"context"
	"time"

	"grovehub/services/integration/internal/app/entity"
)

// @Repository entity=WebhookSubscription
type WatchRepository interface {
	SaveWatch(ctx context.Context, connectionID, historyID string, expires time.Time) error
	GetGmailByMailbox(ctx context.Context, email string) ([]entity.Connection, error)
	ExpiringWatches(ctx context.Context, before time.Time) ([]entity.Connection, error)
}

// PagedRepository supplies stable keyset pages for scheduled watch renewal.
type PagedRepository interface {
	ExpiringWatchesAfter(ctx context.Context, before time.Time, after string, limit int) ([]entity.Connection, error)
}
