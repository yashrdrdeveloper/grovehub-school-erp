package impl

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/id"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	status "grovehub/services/registry/internal/app/constants/domain"
	definitions "grovehub/services/registry/internal/app/constants/error"
	dto "grovehub/services/registry/internal/app/dto/project"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/project"
	"grovehub/services/registry/internal/app/services/helpers"
	"grovehub/services/registry/internal/app/services/project/operations/create/flows"
	"grovehub/services/registry/internal/app/services/project/operations/create/strategies"
	validator "grovehub/services/registry/internal/app/validators/project"
	"time"
)

type Creator struct {
	repository repository.ProjectRepository
	validator  validator.Validator
}

var _ strategies.CreateStrategy = (*Creator)(nil)

func New(repository repository.ProjectRepository, validator validator.Validator) strategies.CreateStrategy {
	return &Creator{repository: repository, validator: validator}
}

func (strategy *Creator) Validate(_ context.Context, state *flows.Create) corepipeline.Outcome[entity.Project] {
	request, err := coreannotation.Process(dto.CreateRequest{RequestBody: state.Input}, strategy.validator.CreateRules())
	if err != nil {
		return corepipeline.Fail[entity.Project](err)
	}
	state.Input = request.RequestBody
	return corepipeline.Next[entity.Project]()
}

func (*Creator) Authorize(ctx context.Context, _ *flows.Create) corepipeline.Outcome[entity.Project] {
	if _, err := scope.Require(ctx, scope.Target{Level: scope.Platform}, capability.ProjectCreate); err != nil {
		return corepipeline.Fail[entity.Project](coreerrors.Wrap(definitions.Forbidden, err))
	}
	return corepipeline.Next[entity.Project]()
}

func (*Creator) Prepare(_ context.Context, state *flows.Create) corepipeline.Outcome[entity.Project] {
	gid, err := id.NewUUIDv7()
	if err != nil {
		return corepipeline.Fail[entity.Project](helpers.RepositoryError(err))
	}
	now := time.Now().UTC()
	state.Value = entity.Project{ProjectID: gid, Code: state.Input.Code, Name: state.Input.Name, Status: status.Disabled, Version: status.InitialVersion, CreatedAt: now, UpdatedAt: now}
	return corepipeline.Next[entity.Project]()
}

func (strategy *Creator) Persist(ctx context.Context, state *flows.Create) corepipeline.Outcome[entity.Project] {
	result, err := strategy.repository.Create(ctx, state.Value)
	if err != nil {
		return corepipeline.Fail[entity.Project](helpers.RepositoryError(err))
	}
	return corepipeline.Return(result, false)
}
