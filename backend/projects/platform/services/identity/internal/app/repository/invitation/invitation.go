package invitation

import (
	"context"
	"time"

	"grovehub/services/identity/internal/app/entity"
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

// Delivery is the redacted persistence projection used by the Identity mail
// reconciliation command. It deliberately contains no address, body or token.
type Delivery struct {
	DeliveryID        string
	AccountID         string
	Purpose           string
	SentAt            *time.Time
	SuppressedAt      *time.Time
	SuppressionReason *string
	LeaseUntil        *time.Time
}

type DeliveryReader interface {
	ListDeliveryPage(ctx context.Context, tenantID, after string, limit int) ([]Delivery, error)
}
