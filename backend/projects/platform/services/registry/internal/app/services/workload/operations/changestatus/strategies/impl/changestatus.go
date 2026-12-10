package impl

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/workload"
	"grovehub/services/registry/internal/app/services/helpers"
	access "grovehub/services/registry/internal/app/services/workload/helpers"
	"grovehub/services/registry/internal/app/services/workload/operations/changestatus/flows"
	"grovehub/services/registry/internal/app/services/workload/operations/changestatus/strategies"
	validator "grovehub/services/registry/internal/app/validators/workload"
)

type StatusChanger struct {
	repository repository.WorkloadRepository
	validator  validator.Validator
}

var _ strategies.ChangeStatusStrategy = (*StatusChanger)(nil)

func New(repository repository.WorkloadRepository, validator validator.Validator) strategies.ChangeStatusStrategy {
	return &StatusChanger{repository: repository, validator: validator}
}
func (*StatusChanger) Authorize(ctx context.Context, _ *flows.ChangeStatus) corepipeline.Outcome[entity.Workload] {
	if err := access.Require(ctx, capability.WorkloadStatus); err != nil {
		return corepipeline.Fail[entity.Workload](err)
	}
	return corepipeline.Next[entity.Workload]()
}
func (strategy *StatusChanger) Validate(_ context.Context, state *flows.ChangeStatus) corepipeline.Outcome[entity.Workload] {
	request, err := coreannotation.Process(dto.StatusRequest{Params: dto.Params{WorkloadID: state.WorkloadID}, RequestBody: state.Input}, strategy.validator.StatusRules())
	if err != nil {
		return corepipeline.Fail[entity.Workload](err)
	}
	state.Input = request.RequestBody
	return corepipeline.Next[entity.Workload]()
}
func (strategy *StatusChanger) Persist(ctx context.Context, state *flows.ChangeStatus) corepipeline.Outcome[entity.Workload] {
	value, err := strategy.repository.ChangeStatus(ctx, state.WorkloadID, state.Input.ExpectedVersion, state.Input.Status)
	if err != nil {
		return corepipeline.Fail[entity.Workload](helpers.RepositoryError(err))
	}
	return corepipeline.Return(value, false)
}
