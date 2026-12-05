package registry

import (
	repo "grovehub/services/identity/internal/app/repository/registry"
	"grovehub/services/identity/internal/app/services/registry"
	serviceimpl "grovehub/services/identity/internal/app/services/registry/impl"
	registerimpl "grovehub/services/identity/internal/app/services/registry/operations/register/impl"
)

// New composes the internal registry capability from its persistence contract.
func New(repository repo.Repository) registry.Service {
	return serviceimpl.New(registerimpl.New(repository))
}
