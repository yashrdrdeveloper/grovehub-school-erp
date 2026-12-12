package impl

import (
	tenantrepo "grovehub/services/registry/internal/app/repository/tenant"
	tenantservice "grovehub/services/registry/internal/app/services/tenant"
	"grovehub/services/registry/internal/app/services/tenant/operations/changestatus"
	changestatusoperationimpl "grovehub/services/registry/internal/app/services/tenant/operations/changestatus/impl"
	statusimpl "grovehub/services/registry/internal/app/services/tenant/operations/changestatus/strategies/impl"
	"grovehub/services/registry/internal/app/services/tenant/operations/create"
	createoperationimpl "grovehub/services/registry/internal/app/services/tenant/operations/create/impl"
	createimpl "grovehub/services/registry/internal/app/services/tenant/operations/create/strategies/impl"
	"grovehub/services/registry/internal/app/services/tenant/operations/get"
	getoperationimpl "grovehub/services/registry/internal/app/services/tenant/operations/get/impl"
	tenantvalidator "grovehub/services/registry/internal/app/validators/tenant"
)

// @Service
type TenantService struct {
	get.GetOperation
	create.CreateOperation
	changestatus.ChangeStatusOperation
}

var _ tenantservice.TenantService = (*TenantService)(nil)

func NewTenantService(repo tenantrepo.TenantRepository, validator tenantvalidator.Validator) tenantservice.TenantService {
	return &TenantService{
		GetOperation:          getoperationimpl.New(repo, validator),
		CreateOperation:       createoperationimpl.New(createimpl.New(repo, validator)),
		ChangeStatusOperation: changestatusoperationimpl.New(statusimpl.New(repo, validator)),
	}
}
