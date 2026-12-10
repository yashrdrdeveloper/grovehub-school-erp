package invitation

import (
	"context"

	"grovehub/services/identity/internal/app/entity"
	"time"
)

// @Repository entity=Invitation
type Repository interface {
	Queue(ctx context.Context, invitation entity.Invitation) error
	Claim(ctx context.Context, now time.Time) (entity.Invitation, bool, error)
	LockClaim(ctx context.Context, invitation entity.Invitation, now time.Time) (bool, error)
	Suppress(ctx context.Context, invitation entity.Invitation, reason string) (entity.Invitation, error)
	Delivered(ctx context.Context, invitationID string) (entity.Invitation, error)
	Retry(ctx context.Context, invitationID string, nextAttempt time.Time) (entity.Invitation, error)
}
type CooldownReader interface {
	RecentSetup(ctx context.Context, accountID string, since time.Time) (bool, error)
}
