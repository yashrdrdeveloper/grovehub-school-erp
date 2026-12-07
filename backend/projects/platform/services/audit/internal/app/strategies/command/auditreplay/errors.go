package auditreplay

import (
	"errors"
	commandconstants "grovehub/services/audit/internal/app/strategies/command/constants"
)

var ErrInfrastructureReplaySourceRequired = errors.New(commandconstants.InfrastructureReplaySourceRequiredMessage)
