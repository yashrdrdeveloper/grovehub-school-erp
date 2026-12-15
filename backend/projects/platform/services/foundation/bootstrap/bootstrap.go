// Package bootstrap exposes the typed runtime composition contract for foundation.
package bootstrap

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"

	internalbootstrap "grovehub/services/foundation/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/foundation/internal/app/bootstrap/impl"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]

var New = bootstrapimpl.NewBootstrap

var NewOperatorPersonClient = bootstrapimpl.NewOperatorPersonClient

var Operator = bootstrapimpl.NewOperatorBootstrap
