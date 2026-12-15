// Package bootstrap exposes the typed runtime composition contract for registry.
package bootstrap

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	internalbootstrap "grovehub/services/registry/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/registry/internal/app/bootstrap/impl"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]

var New = bootstrapimpl.NewBootstrap

var Operator = bootstrapimpl.NewOperatorBootstrap
