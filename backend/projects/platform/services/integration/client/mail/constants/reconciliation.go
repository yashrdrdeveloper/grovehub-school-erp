package constants

import (
	reconciliationauth "grovehub/services/integration/internal/app/constants/authorization"
	mailConstants "grovehub/services/integration/internal/app/constants/communication"
	integrationErrors "grovehub/services/integration/internal/app/constants/error"
)

const (
	ReconciliationPath      = mailConstants.ReconciliationPath
	ReconciliationScope     = reconciliationauth.ReconciliationScope
	ReconciliationSubject   = reconciliationauth.ReconciliationSubject
	ReceiptStateDispatching = mailConstants.DeliveryStateDispatching
	ReceiptStateAccepted    = mailConstants.DeliveryStateAccepted
	MinimumReceiptPageSize  = mailConstants.MinimumReceiptPageSize
	MaximumReceiptPageSize  = mailConstants.MaximumReceiptPageSize
)

var ErrInvalidScope = integrationErrors.ErrInvalidScope
