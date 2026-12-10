package changestatus

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	coredatabase "grovehub/libs/core/database"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	status "grovehub/services/registry/internal/app/constants/domain"
	definitions "grovehub/services/registry/internal/app/constants/error"
	dto "grovehub/services/registry/internal/app/dto/project"
	"grovehub/services/registry/internal/app/entity"
	projectrepo "grovehub/services/registry/internal/app/repository/project"
	tenantrepo "grovehub/services/registry/internal/app/repository/tenant"
	"grovehub/services/registry/internal/app/services/helpers"
	validator "grovehub/services/registry/internal/app/validators/project"
)

type ChangeStatusOperation struct {
	projects  projectrepo.ProjectRepository
	tenants   tenantrepo.TenantRepository
	unit      coredatabase.UnitOfWork
	validator validator.Validator
}

func New(projects projectrepo.ProjectRepository, tenants tenantrepo.TenantRepository, unit coredatabase.UnitOfWork, validate validator.Validator) *ChangeStatusOperation {
	return &ChangeStatusOperation{projects: projects, tenants: tenants, unit: unit, validator: validate}
}

func (operation *ChangeStatusOperation) ChangeStatus(ctx context.Context, projectID string, input dto.StatusInput) (entity.Project, error) {
	request, err := coreannotation.Process(dto.StatusRequest{Params: dto.Params{ProjectID: projectID}, RequestBody: input}, operation.validator.StatusRules())
	if err != nil {
		return entity.Project{}, err
	}
	input = request.RequestBody
	if _, err := scope.Require(ctx, scope.Target{Level: scope.Project, ProjectID: projectID}, capability.ProjectStatus); err != nil {
		return entity.Project{}, coreerrors.Wrap(definitions.Forbidden, err)
	}
	var result entity.Project
	err = operation.unit.Run(ctx, func(tx context.Context) error {
		var err error
		result, err = operation.projects.ChangeStatus(tx, projectID, input.ExpectedVersion, input.Status)
		if err != nil {
			return err
		}
		if input.Status == status.Disabled {
			return operation.tenants.InvalidateProjectSessions(tx, projectID)
		}
		return nil
	})
	return result, helpers.RepositoryError(err)
}
