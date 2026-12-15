// Package bootstrap exposes the typed runtime composition contract for infrastructure.
package bootstrap

import (
	platformbootstrap "grovehub/libs/platform/bootstrap"
	internalbootstrap "grovehub/services/infrastructure/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/infrastructure/internal/app/bootstrap/impl"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]

var New = bootstrapimpl.NewBootstrap

var Operator = bootstrapimpl.NewOperatorBootstrap

var NewEventStore = bootstrapimpl.NewEventStore

var NewReplaySource = bootstrapimpl.NewReplaySource
