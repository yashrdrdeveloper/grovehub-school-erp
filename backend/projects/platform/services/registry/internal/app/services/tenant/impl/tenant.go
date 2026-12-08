package impl

import (
	"context"
	"time"

	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/id"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	status "grovehub/services/registry/internal/app/constants/domain"
	definitions "grovehub/services/registry/internal/app/constants/error"

	dto "grovehub/services/registry/internal/app/dto/tenant"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/tenant"
	"grovehub/services/registry/internal/app/services/helpers"
	"grovehub/services/registry/internal/app/services/tenant"
	validator "grovehub/services/registry/internal/app/validators/tenant/impl"
)

// @Service
type TenantService struct {
	repository repository.TenantRepository
}

func NewTenantService(repo repository.TenantRepository) tenant.TenantService {
	return &TenantService{repository: repo}
}

func (s *TenantService) Get(ctx context.Context, projectID, tenantID string) (entity.Tenant, error) {
	if _, err := coreannotation.Process(dto.GetRequest{Params: dto.Params{ProjectID: projectID, TenantID: tenantID}}, validator.NewTenantValidator().GetRules()); err != nil {
		return entity.Tenant{}, err
	}
	target := scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: tenantID}
	if _, err := scope.Require(ctx, target, capability.TenantRead); err != nil {
		return entity.Tenant{}, coreerrors.Wrap(definitions.Forbidden, err)
	}
	result, err := s.repository.Find(ctx, projectID, tenantID)
	return result, helpers.RepositoryError(err)
}

func (s *TenantService) Create(ctx context.Context, projectID string, input dto.CreateInput) (entity.Tenant, error) {
	request, err := coreannotation.Process(dto.CreateRequest{Params: dto.ProjectParams{ProjectID: projectID}, RequestBody: input}, validator.NewTenantValidator().CreateRules())
	if err != nil {
		return entity.Tenant{}, err
	}
	input = request.RequestBody
	target := scope.Target{Level: scope.Project, ProjectID: projectID}
	if _, err := scope.Require(ctx, target, capability.TenantCreate); err != nil {
		return entity.Tenant{}, coreerrors.Wrap(definitions.Forbidden, err)
	}
	gid, err := id.NewUUIDv7()
	if err != nil {
		return entity.Tenant{}, helpers.RepositoryError(err)
	}
	now := time.Now().UTC()
	value := entity.Tenant{
		TenantID:          gid,
		ProjectID:         projectID,
		ExternalReference: input.ExternalReference,
		SessionGeneration: status.InitialGeneration,
		Status:            status.Disabled,
		Version:           status.InitialVersion,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	result, err := s.repository.Create(ctx, value)
	return result, helpers.RepositoryError(err)
}

func (s *TenantService) ChangeStatus(ctx context.Context, projectID, tenantID string, input dto.StatusInput) (entity.Tenant, error) {
	request, err := coreannotation.Process(dto.StatusRequest{Params: dto.Params{ProjectID: projectID, TenantID: tenantID}, RequestBody: input}, validator.NewTenantValidator().StatusRules())
	if err != nil {
		return entity.Tenant{}, err
	}
	input = request.RequestBody
	target := scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: tenantID}
	if _, err := scope.Require(ctx, target, capability.TenantStatus); err != nil {
		return entity.Tenant{}, coreerrors.Wrap(definitions.Forbidden, err)
	}
	result, err := s.repository.ChangeStatus(ctx, projectID, tenantID, input.ExpectedVersion, input.Status)
	return result, helpers.RepositoryError(err)
}
