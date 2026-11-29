package messaging

import (
    "context"
    "time"

    dto "grovehub/services/infrastructure/internal/app/dto/messaging"
    "grovehub/services/infrastructure/internal/app/entity"
)

// Repository owns durable delivery state and lives behind Infrastructure.
// @Repository entity=Messaging
type Repository interface {
    Enqueue(ctx context.Context, event dto.Event) error
    Claim(ctx context.Context, limit int, lease time.Duration) ([]entity.Messaging, error)
    MarkSent(ctx context.Context, entry entity.Messaging) error
    MarkRetry(ctx context.Context, entry entity.Messaging) error
    PruneSent(ctx context.Context, olderThan time.Time, limit int) (int64, error)
}
