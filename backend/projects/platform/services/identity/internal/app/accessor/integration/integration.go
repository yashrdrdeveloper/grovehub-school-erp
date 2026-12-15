// Package integration defines Identity's dependency on Integration capabilities.
package integration

import (
	"context"

	connection "grovehub/services/integration/client/connection"
)

type (
	SystemMailRequest = connection.SystemMailRequest
	SystemMailReceipt = connection.SystemMailReceipt
)

var (
	ErrMailDeliveryUncertain = connection.ErrMailDeliveryUncertain
	ErrMailDeliveryConflict  = connection.ErrMailDeliveryConflict
)

// @Accessor integrationAccessor
type Accessor interface {
	// @RequestConsumer connectionClient.SendSystemMail
	SendSystemMail(ctx context.Context, tenantID string, request SystemMailRequest) (SystemMailReceipt, error)
}
