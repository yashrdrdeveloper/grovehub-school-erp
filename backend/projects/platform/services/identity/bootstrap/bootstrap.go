// Package bootstrap exposes the typed runtime composition contract for identity.
package bootstrap

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"

	internalbootstrap "grovehub/services/identity/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/identity/internal/app/bootstrap/impl"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]

var New = bootstrapimpl.NewBootstrap

var NewRegistryAccessor = bootstrapimpl.NewRegistryAccessor

var Operator = bootstrapimpl.NewOperatorBootstrap

var OperatorWithFoundationClientFactory = bootstrapimpl.NewOperatorBootstrapWithFoundation
var OperatorWithClients = bootstrapimpl.NewOperatorBootstrapWithClients
