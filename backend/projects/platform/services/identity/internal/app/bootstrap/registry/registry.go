package registry

import (
	"grovehub/services/identity/internal/app/repository/feature"
	"grovehub/services/identity/internal/app/repository/permission"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/registry"
	serviceimpl "grovehub/services/identity/internal/app/services/registry/impl"
	registerimpl "grovehub/services/identity/internal/app/services/registry/operations/register/impl"
)

// New composes the internal registry capability from its persistence contract.
func New(features feature.Repository, permissions permission.Repository, guard authority.GlobalGuard) registry.Service {
	return serviceimpl.New(registerimpl.New(features, permissions, guard))
}
