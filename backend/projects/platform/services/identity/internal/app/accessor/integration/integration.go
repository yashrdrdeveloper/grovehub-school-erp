// Package integration defines Identity's dependency on Integration capabilities.
package integration

import connection "grovehub/services/integration/client/connection"

type (
	Client            = connection.Client
	Accessor          = connection.Client
	SystemMailRequest = connection.SystemMailRequest
	SystemMailReceipt = connection.SystemMailReceipt
)

var (
	ErrMailDeliveryUncertain = connection.ErrMailDeliveryUncertain
	ErrMailDeliveryConflict  = connection.ErrMailDeliveryConflict
)
