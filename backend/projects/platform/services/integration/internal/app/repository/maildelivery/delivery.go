package maildelivery

import (
	"context"

	"grovehub/services/integration/internal/app/constants/communication"
)

type Record struct {
	RequestHash string
	State       string
}

const (
	Dispatching = communication.DeliveryStateDispatching
	Accepted    = communication.DeliveryStateAccepted
)

type Repository interface {
	Find(ctx context.Context, tenantID string, deliveryID string) (Record, bool, error)
	Reserve(ctx context.Context, tenantID string, deliveryID string, requestHash string) (bool, error)
	Accept(ctx context.Context, tenantID string, deliveryID string, requestHash string) error
}
