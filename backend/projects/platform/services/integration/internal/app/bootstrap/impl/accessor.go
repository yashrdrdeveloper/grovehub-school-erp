package impl

import (
	"grovehub/libs/platform/authorization"
	"grovehub/libs/platform/session"
	identityaccessor "grovehub/services/integration/internal/app/accessor/identity"
	identityaccessorimpl "grovehub/services/integration/internal/app/accessor/identity/impl"
	registryaccessor "grovehub/services/integration/internal/app/accessor/registry"
	registryaccessorimpl "grovehub/services/integration/internal/app/accessor/registry/impl"
)

// NewRegistryAccessor binds Registry's generic public contracts to
// Integration's local dependency boundary.
func NewRegistryAccessor(verifier authorization.Verifier, tenantState session.TenantStateLookup) registryaccessor.Accessor {
	return registryaccessorimpl.New(verifier, tenantState)
}

// NewIdentityAccessor binds Integration's generic session verification port
// to Identity after the service runtimes have been composed.
func NewIdentityAccessor(resolve func() session.AccessVerifier) identityaccessor.Accessor {
	return identityaccessorimpl.New(resolve)
}
