package create

import (
	"context"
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
	validator "grovehub/services/registry/internal/app/validators/tenant"
	"time"
)

type CreateOperation struct {
	repository repository.TenantRepository
	validator  validator.Validator
}

func New(repo repository.TenantRepository, validate validator.Validator) *CreateOperation {
	return &CreateOperation{repository: repo, validator: validate}
}

func (operation *CreateOperation) Create(ctx context.Context, projectID string, input dto.CreateInput) (entity.Tenant, error) {
	request, err := coreannotation.Process(dto.CreateRequest{Params: dto.ProjectParams{ProjectID: projectID}, RequestBody: input}, operation.validator.CreateRules())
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
	value := entity.Tenant{TenantID: gid, ProjectID: projectID, ExternalReference: input.ExternalReference, SessionGeneration: status.InitialGeneration, Status: status.Disabled, Version: status.InitialVersion, CreatedAt: now, UpdatedAt: now}
	result, err := operation.repository.Create(ctx, value)
	return result, helpers.RepositoryError(err)
}
