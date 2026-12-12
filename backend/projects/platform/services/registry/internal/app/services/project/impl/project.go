package impl

import (
	"grovehub/libs/core/database"
	projectrepo "grovehub/services/registry/internal/app/repository/project"
	tenantrepo "grovehub/services/registry/internal/app/repository/tenant"
	projectservice "grovehub/services/registry/internal/app/services/project"
	"grovehub/services/registry/internal/app/services/project/operations/changestatus"
	changestatusoperationimpl "grovehub/services/registry/internal/app/services/project/operations/changestatus/impl"
	statusimpl "grovehub/services/registry/internal/app/services/project/operations/changestatus/strategies/impl"
	"grovehub/services/registry/internal/app/services/project/operations/create"
	createoperationimpl "grovehub/services/registry/internal/app/services/project/operations/create/impl"
	createimpl "grovehub/services/registry/internal/app/services/project/operations/create/strategies/impl"
	"grovehub/services/registry/internal/app/services/project/operations/get"
	getoperationimpl "grovehub/services/registry/internal/app/services/project/operations/get/impl"
	projectvalidator "grovehub/services/registry/internal/app/validators/project"
)

// @Service
type ProjectService struct {
	get.GetOperation
	create.CreateOperation
	changestatus.ChangeStatusOperation
}

var _ projectservice.ProjectService = (*ProjectService)(nil)

func NewProjectService(repo projectrepo.ProjectRepository, tenants tenantrepo.TenantRepository, unit database.UnitOfWork, validator projectvalidator.Validator) projectservice.ProjectService {
	return &ProjectService{
		GetOperation:          getoperationimpl.New(repo, validator),
		CreateOperation:       createoperationimpl.New(createimpl.New(repo, validator)),
		ChangeStatusOperation: changestatusoperationimpl.New(statusimpl.New(repo, tenants, unit, validator)),
	}
}
