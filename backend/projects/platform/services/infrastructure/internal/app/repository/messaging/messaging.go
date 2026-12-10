package messaging

import (
	"context"
	"errors"
	"time"

	"grovehub/services/infrastructure/internal/app/entity"
)

var ErrNotFound = errors.New("published message not found")

// Repository owns durable delivery state and lives behind Infrastructure.
// @Repository entity=Messaging
type Repository interface {
	Enqueue(ctx context.Context, entry entity.Messaging) error
	Claim(ctx context.Context, limit int, lease time.Duration) ([]entity.Messaging, error)
	MarkSent(ctx context.Context, entry entity.Messaging) error
	MarkRetry(ctx context.Context, entry entity.Messaging, nextAttemptAt time.Time) error
	PruneSent(ctx context.Context, olderThan time.Time, limit int) (int64, error)
	Published(ctx context.Context, projectID, tenantID, eventID string) (entity.Messaging, error)
}
