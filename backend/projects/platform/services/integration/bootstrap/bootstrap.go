// Package bootstrap exposes Integration's typed composition contracts.
package bootstrap

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	internalbootstrap "grovehub/services/integration/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/integration/internal/app/bootstrap/impl"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]

var New = bootstrapimpl.NewBootstrap
var Operator = bootstrapimpl.NewOperatorBootstrap
var NewOperatorMailClient = bootstrapimpl.NewOperatorMailClient
var NewRegistryAccessor = bootstrapimpl.NewRegistryAccessor
var NewIdentityAccessor = bootstrapimpl.NewIdentityAccessor
