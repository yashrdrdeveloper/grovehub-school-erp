package impl

import (
	projectcatalog "grovehub/services/identity/internal/app/services/projectcatalog"
	activateoperation "grovehub/services/identity/internal/app/services/projectcatalog/operations/activate"
	entitlementoperation "grovehub/services/identity/internal/app/services/projectcatalog/operations/entitlement"
	provisionoperation "grovehub/services/identity/internal/app/services/projectcatalog/operations/provision"
	registeroperation "grovehub/services/identity/internal/app/services/projectcatalog/operations/register"
)

type Service struct {
	registeroperation.Registrar
	activateoperation.Activation
	entitlementoperation.EntitlementSetter
	provisionoperation.BootstrapProvisioner
}

var _ projectcatalog.Service = (*Service)(nil)

func NewService(register registeroperation.Registrar, activate activateoperation.Activation, entitlement entitlementoperation.EntitlementSetter, provision provisionoperation.BootstrapProvisioner) projectcatalog.Service {
	return &Service{Registrar: register, Activation: activate, EntitlementSetter: entitlement, BootstrapProvisioner: provision}
}
