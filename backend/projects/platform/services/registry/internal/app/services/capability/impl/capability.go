package impl

import (
	"grovehub/services/registry/internal/app/repository/capability"
	capabilityservice "grovehub/services/registry/internal/app/services/capability"
	"grovehub/services/registry/internal/app/services/capability/operations/provisionbootstrap"
	"grovehub/services/registry/internal/app/services/capability/operations/register"
)

// @Service
type Service struct {
	*register.RegisterOperation
	*provisionbootstrap.ProvisionBootstrapOperation
}

var _ capabilityservice.Service = (*Service)(nil)

func New(repository capability.Repository) capabilityservice.Service {
	return &Service{RegisterOperation: register.New(repository), ProvisionBootstrapOperation: provisionbootstrap.New(repository)}
}
