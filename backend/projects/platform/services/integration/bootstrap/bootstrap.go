// Package bootstrap exposes the typed runtime composition contract for integration.
package bootstrap

import (
	"gorm.io/gorm"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
	registryaccessor "grovehub/services/integration/internal/app/accessor/registry"
	registryaccessorimpl "grovehub/services/integration/internal/app/accessor/registry/impl"
	internalbootstrap "grovehub/services/integration/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/integration/internal/app/bootstrap/impl"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]

func New() Bootstrap { return bootstrapimpl.NewBootstrap() }

// NewRegistryAccessor binds Registry's generic public contracts to
// Integration's local dependency boundary.
func NewRegistryAccessor(verifier authorization.Verifier, tenantState session.TenantStateLookup) registryaccessor.Accessor {
	return registryaccessorimpl.New(verifier, tenantState)
}

func Operator() platformbootstrap.Service[*gorm.DB] { return bootstrapimpl.NewOperatorBootstrap() }
