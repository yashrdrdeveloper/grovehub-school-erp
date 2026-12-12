package projectcatalog

import (
	"grovehub/services/identity/internal/app/services/projectcatalog/operations/activate"
	"grovehub/services/identity/internal/app/services/projectcatalog/operations/entitlement"
	"grovehub/services/identity/internal/app/services/projectcatalog/operations/provision"
	"grovehub/services/identity/internal/app/services/projectcatalog/operations/register"
)

// Repository preserves the focused registration contract used by the controller.
type Repository interface {
	register.Registrar
}

// Service composes the four project-owned catalog operations.
type Service interface {
	register.Registrar
	activate.Activation
	entitlement.EntitlementSetter
	provision.BootstrapProvisioner
}
