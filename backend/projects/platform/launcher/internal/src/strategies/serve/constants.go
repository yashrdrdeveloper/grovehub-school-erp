package serve

import (
	"time"

	commandconstants "grovehub/launcher/internal/src/operations/command/constants"
)

const (
	usageMessage             = "usage: " + commandconstants.ExecutableName + " " + commandconstants.ServeCommandName
	startingMessage          = "starting GroveHub"
	stoppedWithErrorMessage  = "GroveHub stopped with error"
	telemetryShutdownMessage = "OpenTelemetry shutdown failed"
	launcherPhase            = "0.1.1"
	telemetryShutdownTimeout = 5 * time.Second
)
