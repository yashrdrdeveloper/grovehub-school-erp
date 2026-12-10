package impl

import (
	"grovehub/services/registry/internal/app/repository/capability"
	capabilityservice "grovehub/services/registry/internal/app/services/capability"
	"grovehub/services/registry/internal/app/services/capability/operations/provisionbootstrap"
	provisionbootstrapimpl "grovehub/services/registry/internal/app/services/capability/operations/provisionbootstrap/strategies/impl"
	"grovehub/services/registry/internal/app/services/capability/operations/register"
	registerimpl "grovehub/services/registry/internal/app/services/capability/operations/register/strategies/impl"
)

// @Service
type Service struct {
	*register.RegisterOperation
	*provisionbootstrap.ProvisionBootstrapOperation
}

var _ capabilityservice.Service = (*Service)(nil)

func New(repository capability.Repository) capabilityservice.Service {
	return &Service{
		RegisterOperation:           register.New(registerimpl.New(repository)),
		ProvisionBootstrapOperation: provisionbootstrap.New(provisionbootstrapimpl.New(repository)),
	}
}
