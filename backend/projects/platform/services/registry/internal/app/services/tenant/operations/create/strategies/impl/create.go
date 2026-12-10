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
	dto "grovehub/services/registry/internal/app/dto/tenant"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/tenant"
	"grovehub/services/registry/internal/app/services/helpers"
	"grovehub/services/registry/internal/app/services/tenant/operations/create/flows"
	"grovehub/services/registry/internal/app/services/tenant/operations/create/strategies"
	validator "grovehub/services/registry/internal/app/validators/tenant"
	"time"
)

type Creator struct {
	repository repository.TenantRepository
	validator  validator.Validator
}

var _ strategies.CreateStrategy = (*Creator)(nil)

func New(repository repository.TenantRepository, validator validator.Validator) strategies.CreateStrategy {
	return &Creator{repository: repository, validator: validator}
}

func (strategy *Creator) Validate(_ context.Context, state *flows.Create) corepipeline.Outcome[entity.Tenant] {
	request, err := coreannotation.Process(dto.CreateRequest{Params: dto.ProjectParams{ProjectID: state.ProjectID}, RequestBody: state.Input}, strategy.validator.CreateRules())
	if err != nil {
		return corepipeline.Fail[entity.Tenant](err)
	}
	state.Input = request.RequestBody
	return corepipeline.Next[entity.Tenant]()
}
func (*Creator) Authorize(ctx context.Context, state *flows.Create) corepipeline.Outcome[entity.Tenant] {
	if _, err := scope.Require(ctx, scope.Target{Level: scope.Project, ProjectID: state.ProjectID}, capability.TenantCreate); err != nil {
		return corepipeline.Fail[entity.Tenant](coreerrors.Wrap(definitions.Forbidden, err))
	}
	return corepipeline.Next[entity.Tenant]()
}
func (*Creator) Prepare(_ context.Context, state *flows.Create) corepipeline.Outcome[entity.Tenant] {
	id, err := id.NewUUIDv7()
	if err != nil {
		return corepipeline.Fail[entity.Tenant](helpers.RepositoryError(err))
	}
	now := time.Now().UTC()
	state.Value = entity.Tenant{TenantID: id, ProjectID: state.ProjectID, ExternalReference: state.Input.ExternalReference, SessionGeneration: status.InitialGeneration, Status: status.Disabled, Version: status.InitialVersion, CreatedAt: now, UpdatedAt: now}
	return corepipeline.Next[entity.Tenant]()
}
func (strategy *Creator) Persist(ctx context.Context, state *flows.Create) corepipeline.Outcome[entity.Tenant] {
	value, err := strategy.repository.Create(ctx, state.Value)
	if err != nil {
		return corepipeline.Fail[entity.Tenant](helpers.RepositoryError(err))
	}
	return corepipeline.Return(value, false)
}
