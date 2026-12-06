// Package foundation exposes the typed runtime bootstrap for callers that
// compose the service directly. Platform Launcher imports foundation/bootstrap.
package foundation

import (
	servicebootstrap "grovehub/services/foundation/bootstrap"
	internalbootstrap "grovehub/services/foundation/internal/app/bootstrap"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime

func Bootstrap() servicebootstrap.Bootstrap { return servicebootstrap.New() }
