package constants

import (
	"time"

	commandconstants "grovehub/launcher/internal/src/operations/command/constants"
)

const (
	UsageMessage                 = "usage: " + commandconstants.ExecutableName + " " + commandconstants.ServeCommandName
	ConfigurationRequiredMessage = "serve strategy configuration required"
	StartingMessage              = "starting GroveHub"
	StoppedWithErrorMessage      = "GroveHub stopped with error"
	TelemetryShutdownMessage     = "OpenTelemetry shutdown failed"
	LauncherPhase                = "0.1.1"
	TelemetryShutdownTimeout     = 5 * time.Second
)
