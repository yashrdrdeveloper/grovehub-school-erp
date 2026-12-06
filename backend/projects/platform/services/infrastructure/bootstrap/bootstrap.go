// Package bootstrap exposes the typed runtime composition contract for infrastructure.
package bootstrap

import (
	"gorm.io/gorm"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	internalbootstrap "grovehub/services/infrastructure/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/infrastructure/internal/app/bootstrap/impl"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]

func New() Bootstrap { return bootstrapimpl.NewBootstrap() }

func Operator() platformbootstrap.Service[*gorm.DB] { return bootstrapimpl.NewOperatorBootstrap() }
