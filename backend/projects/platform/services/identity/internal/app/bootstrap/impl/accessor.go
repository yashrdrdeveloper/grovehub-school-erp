package impl

import (
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/session"
	registryaccessor "grovehub/services/identity/internal/app/accessor/registry"
	registryaccessorimpl "grovehub/services/identity/internal/app/accessor/registry/impl"
)

// NewRegistryAccessor binds Registry's generic public contracts to Identity's
// local dependency boundary.
func NewRegistryAccessor(verifier authorization.Verifier, tenantState session.TenantStateLookup) registryaccessor.Accessor {
	return registryaccessorimpl.New(verifier, tenantState)
}
