package impl

import (
	tenantrepo "grovehub/services/registry/internal/app/repository/tenant"
	tenantservice "grovehub/services/registry/internal/app/services/tenant"
	"grovehub/services/registry/internal/app/services/tenant/operations/changestatus"
	"grovehub/services/registry/internal/app/services/tenant/operations/create"
	"grovehub/services/registry/internal/app/services/tenant/operations/get"
	tenantvalidator "grovehub/services/registry/internal/app/validators/tenant"
)

// @Service
type TenantService struct {
	*get.GetOperation
	*create.CreateOperation
	*changestatus.ChangeStatusOperation
}

var _ tenantservice.TenantService = (*TenantService)(nil)

func NewTenantService(repo tenantrepo.TenantRepository, validator tenantvalidator.Validator) tenantservice.TenantService {
	return &TenantService{
		GetOperation:          get.New(repo, validator),
		CreateOperation:       create.New(repo, validator),
		ChangeStatusOperation: changestatus.New(repo, validator),
	}
}
