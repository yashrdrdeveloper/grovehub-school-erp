// Package bootstrap exposes the typed runtime composition contract for audit.
package bootstrap

import (
	"gorm.io/gorm"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	internalbootstrap "grovehub/services/audit/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/audit/internal/app/bootstrap/impl"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]

func New() Bootstrap { return bootstrapimpl.NewBootstrap() }

func Operator() platformbootstrap.Service[*gorm.DB] { return bootstrapimpl.NewOperatorBootstrap() }
