package impl

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/id"
	corepipeline "grovehub/libs/core/pipeline"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	status "grovehub/services/registry/internal/app/constants/domain"
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/workload"
	"grovehub/services/registry/internal/app/services/helpers"
	access "grovehub/services/registry/internal/app/services/workload/helpers"
	"grovehub/services/registry/internal/app/services/workload/operations/create/flows"
	"grovehub/services/registry/internal/app/services/workload/operations/create/strategies"
	validator "grovehub/services/registry/internal/app/validators/workload"
	"time"
)

type Creator struct {
	repository repository.WorkloadRepository
	validator  validator.Validator
}

var _ strategies.CreateStrategy = (*Creator)(nil)

func New(repository repository.WorkloadRepository, validator validator.Validator) strategies.CreateStrategy {
	return &Creator{repository: repository, validator: validator}
}
func (*Creator) Authorize(ctx context.Context, _ *flows.Create) corepipeline.Outcome[entity.Workload] {
	if err := access.Require(ctx, capability.WorkloadCreate); err != nil {
		return corepipeline.Fail[entity.Workload](err)
	}
	return corepipeline.Next[entity.Workload]()
}
func (strategy *Creator) Validate(_ context.Context, state *flows.Create) corepipeline.Outcome[entity.Workload] {
	request, err := coreannotation.Process(dto.CreateRequest{RequestBody: state.Input}, strategy.validator.CreateRules())
	if err != nil {
		return corepipeline.Fail[entity.Workload](err)
	}
	state.Input = request.RequestBody
	return corepipeline.Next[entity.Workload]()
}
func (*Creator) Prepare(_ context.Context, state *flows.Create) corepipeline.Outcome[entity.Workload] {
	workloadID, err := id.NewUUIDv7()
	if err != nil {
		return corepipeline.Fail[entity.Workload](helpers.RepositoryError(err))
	}
	now := time.Now().UTC()
	state.Value = entity.Workload{WorkloadID: workloadID, ProjectID: state.Input.ProjectID, Issuer: state.Input.Issuer, Subject: state.Input.Subject, Status: status.Disabled, Version: status.InitialVersion, CreatedAt: now, UpdatedAt: now}
	return corepipeline.Next[entity.Workload]()
}
func (strategy *Creator) Persist(ctx context.Context, state *flows.Create) corepipeline.Outcome[entity.Workload] {
	value, err := strategy.repository.Create(ctx, state.Value)
	if err != nil {
		return corepipeline.Fail[entity.Workload](helpers.RepositoryError(err))
	}
	return corepipeline.Return(value, false)
}
