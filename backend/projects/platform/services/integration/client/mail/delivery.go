package mail

import (
	"context"
	"time"
)

// Delivery represents a caller-owned mail job without message content,
// recipient addresses, credentials or request hashes.
type Delivery struct {
	DeliveryID        string
	AccountID         string
	Purpose           string
	SentAt            *time.Time
	SuppressedAt      *time.Time
	SuppressionReason *string
	LeaseUntil        *time.Time
}

// JobReader provides tenant-scoped, ascending delivery ID pages.
// For the local reconciliation client it must honor the context-bound
// database snapshot shared with Integration's receipt reader.
type JobReader interface {
	ListDeliveryPage(ctx context.Context, tenantID, after string, limit int) ([]Delivery, error)
}
