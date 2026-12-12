package impl

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	definitions "grovehub/services/registry/internal/app/constants/error"
	dto "grovehub/services/registry/internal/app/dto/project"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/project"
	"grovehub/services/registry/internal/app/services/helpers"
	validator "grovehub/services/registry/internal/app/validators/project"
)

type GetOperation struct {
	repository repository.ProjectRepository
	validator  validator.Validator
}

func New(repo repository.ProjectRepository, validate validator.Validator) *GetOperation {
	return &GetOperation{repository: repo, validator: validate}
}

func (operation *GetOperation) Get(ctx context.Context, projectID string) (entity.Project, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.validator) {
		return entity.Project{}, coreerrors.NewError(definitions.Unavailable)
	}
	if _, err := coreannotation.Process(dto.GetRequest{Params: dto.Params{ProjectID: projectID}}, operation.validator.GetRules()); err != nil {
		return entity.Project{}, err
	}
	target := scope.Target{Level: scope.Project, ProjectID: projectID}
	if _, err := scope.Require(ctx, target, capability.ProjectRead); err != nil {
		return entity.Project{}, coreerrors.Wrap(definitions.Forbidden, err)
	}
	if utils.IsNull(operation.repository) {
		return entity.Project{}, coreerrors.NewError(definitions.Unavailable)
	}
	result, err := operation.repository.Find(ctx, projectID)
	return result, helpers.RepositoryError(err)
}
