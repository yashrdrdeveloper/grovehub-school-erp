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
	dto "grovehub/services/registry/internal/app/dto/project"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/project"
	"grovehub/services/registry/internal/app/services/helpers"
	validator "grovehub/services/registry/internal/app/validators/project"
	"time"
)

type CreateOperation struct {
	repository repository.ProjectRepository
	validator  validator.Validator
}

func New(repo repository.ProjectRepository, validate validator.Validator) *CreateOperation {
	return &CreateOperation{repository: repo, validator: validate}
}

func (operation *CreateOperation) Create(ctx context.Context, input dto.CreateInput) (entity.Project, error) {
	request, err := coreannotation.Process(dto.CreateRequest{RequestBody: input}, operation.validator.CreateRules())
	if err != nil {
		return entity.Project{}, err
	}
	input = request.RequestBody
	if _, err := scope.Require(ctx, scope.Target{Level: scope.Platform}, capability.ProjectCreate); err != nil {
		return entity.Project{}, coreerrors.Wrap(definitions.Forbidden, err)
	}
	gid, err := id.NewUUIDv7()
	if err != nil {
		return entity.Project{}, helpers.RepositoryError(err)
	}
	now := time.Now().UTC()
	value := entity.Project{ProjectID: gid, Code: input.Code, Name: input.Name, Status: status.Disabled, Version: status.InitialVersion, CreatedAt: now, UpdatedAt: now}
	result, err := operation.repository.Create(ctx, value)
	return result, helpers.RepositoryError(err)
}
