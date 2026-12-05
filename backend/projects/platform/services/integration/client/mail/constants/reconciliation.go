package constants

import (
	integrationErrors "grovehub/services/integration/internal/app/constants/error"
	mailConstants "grovehub/services/integration/internal/app/constants/communication"
	reconciliationauth "grovehub/services/integration/internal/app/constants/authorization"
)

const (
	ReconciliationPath = mailConstants.ReconciliationPath
	ReconciliationScope = reconciliationauth.ReconciliationScope
	ReconciliationSubject = reconciliationauth.ReconciliationSubject
)

var ErrInvalidScope = integrationErrors.ErrInvalidScope
