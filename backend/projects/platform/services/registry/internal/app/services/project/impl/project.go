package impl

import (
	"grovehub/libs/core/database"
	projectrepo "grovehub/services/registry/internal/app/repository/project"
	tenantrepo "grovehub/services/registry/internal/app/repository/tenant"
	projectservice "grovehub/services/registry/internal/app/services/project"
	"grovehub/services/registry/internal/app/services/project/operations/changestatus"
	"grovehub/services/registry/internal/app/services/project/operations/create"
	"grovehub/services/registry/internal/app/services/project/operations/get"
	projectvalidator "grovehub/services/registry/internal/app/validators/project"
)

// @Service
type ProjectService struct {
	*get.GetOperation
	*create.CreateOperation
	*changestatus.ChangeStatusOperation
}

var _ projectservice.ProjectService = (*ProjectService)(nil)

func NewProjectService(repo projectrepo.ProjectRepository, tenants tenantrepo.TenantRepository, unit database.UnitOfWork, validator projectvalidator.Validator) projectservice.ProjectService {
	return &ProjectService{
		GetOperation:          get.New(repo, validator),
		CreateOperation:       create.New(repo, validator),
		ChangeStatusOperation: changestatus.New(repo, tenants, unit, validator),
	}
}
