package impl

import (
	"context"
	"time"

	coreannotation "grovehub/libs/core/annotation"
	coredatabase "grovehub/libs/core/database"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/id"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	status "grovehub/services/registry/internal/app/constants/domain"
	definitions "grovehub/services/registry/internal/app/constants/error"

	dto "grovehub/services/registry/internal/app/dto/project"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/project"
	tenantrepository "grovehub/services/registry/internal/app/repository/tenant"
	"grovehub/services/registry/internal/app/services/helpers"
	"grovehub/services/registry/internal/app/services/project"
	validator "grovehub/services/registry/internal/app/validators/project/impl"
)

// @Service
type ProjectService struct {
	repository repository.ProjectRepository
	tenants    tenantrepository.TenantRepository
	unit       coredatabase.UnitOfWork
}

func NewProjectService(repo repository.ProjectRepository, tenants tenantrepository.TenantRepository, unit coredatabase.UnitOfWork) project.ProjectService {
	return &ProjectService{repository: repo, tenants: tenants, unit: unit}
}

func (s *ProjectService) Get(ctx context.Context, projectID string) (entity.Project, error) {
	if _, err := coreannotation.Process(dto.GetRequest{Params: dto.Params{ProjectID: projectID}}, validator.NewProjectValidator().GetRules()); err != nil {
		return entity.Project{}, err
	}
	target := scope.Target{Level: scope.Project, ProjectID: projectID}
	if _, err := scope.Require(ctx, target, capability.ProjectRead); err != nil {
		return entity.Project{}, coreerrors.Wrap(definitions.Forbidden, err)
	}
	result, err := s.repository.Find(ctx, projectID)
	return result, helpers.RepositoryError(err)
}

func (s *ProjectService) Create(ctx context.Context, input dto.CreateInput) (entity.Project, error) {
	request, err := coreannotation.Process(dto.CreateRequest{RequestBody: input}, validator.NewProjectValidator().CreateRules())
	if err != nil {
		return entity.Project{}, err
	}
	input = request.RequestBody
	target := scope.Target{Level: scope.Platform}
	if _, err := scope.Require(ctx, target, capability.ProjectCreate); err != nil {
		return entity.Project{}, coreerrors.Wrap(definitions.Forbidden, err)
	}
	gid, err := id.NewUUIDv7()
	if err != nil {
		return entity.Project{}, helpers.RepositoryError(err)
	}
	now := time.Now().UTC()
	value := entity.Project{
		ProjectID: gid,
		Code:      input.Code,
		Name:      input.Name,
		Status:    status.Disabled,
		Version:   status.InitialVersion,
		CreatedAt: now,
		UpdatedAt: now,
	}
	result, err := s.repository.Create(ctx, value)
	return result, helpers.RepositoryError(err)
}

func (s *ProjectService) ChangeStatus(ctx context.Context, projectID string, input dto.StatusInput) (entity.Project, error) {
	request, err := coreannotation.Process(dto.StatusRequest{Params: dto.Params{ProjectID: projectID}, RequestBody: input}, validator.NewProjectValidator().StatusRules())
	if err != nil {
		return entity.Project{}, err
	}
	input = request.RequestBody
	target := scope.Target{Level: scope.Project, ProjectID: projectID}
	if _, err := scope.Require(ctx, target, capability.ProjectStatus); err != nil {
		return entity.Project{}, coreerrors.Wrap(definitions.Forbidden, err)
	}
	var result entity.Project
	err = s.unit.Run(ctx, func(tx context.Context) error {
		var err error
		result, err = s.repository.ChangeStatus(tx, projectID, input.ExpectedVersion, input.Status)
		if err != nil {
			return err
		}
		if input.Status == status.Disabled {
			return s.tenants.InvalidateProjectSessions(tx, projectID)
		}
		return nil
	})
	return result, helpers.RepositoryError(err)
}
