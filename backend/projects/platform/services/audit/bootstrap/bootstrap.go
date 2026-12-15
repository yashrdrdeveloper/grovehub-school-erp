// Package bootstrap exposes the typed runtime composition contract for audit.
package bootstrap

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	internalbootstrap "grovehub/services/audit/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/audit/internal/app/bootstrap/impl"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]

var New = bootstrapimpl.NewBootstrap

var Operator = bootstrapimpl.NewOperatorBootstrap

var OperatorWithReplaySourceFactory = bootstrapimpl.NewOperatorBootstrapWithReplaySourceFactory
