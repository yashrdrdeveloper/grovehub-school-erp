package maildelivery

import (
	"context"

	"grovehub/services/integration/internal/app/constants/communication"
	"time"
)

type Record struct {
	RequestHash string
	State       string
}

const (
	Dispatching = communication.DeliveryStateDispatching
	Accepted    = communication.DeliveryStateAccepted
)

// @Repository entity=MailDelivery
type Repository interface {
	Find(ctx context.Context, tenantID string, deliveryID string) (Record, bool, error)
	Reserve(ctx context.Context, tenantID string, deliveryID string, requestHash string) (bool, error)
	Accept(ctx context.Context, tenantID string, deliveryID string, requestHash string) error
}
type Receipt struct {
	DeliveryID string
	State      string
	ReservedAt *time.Time
	AcceptedAt *time.Time
}

type ReceiptReader interface {
	ListReceiptPage(context.Context, string, string, int) ([]Receipt, error)
}
