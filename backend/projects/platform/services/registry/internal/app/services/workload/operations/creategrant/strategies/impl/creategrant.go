package impl

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/id"
	"grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/workloadgrant"
	"grovehub/services/registry/internal/app/services/helpers"
	access "grovehub/services/registry/internal/app/services/workload/helpers"
	"grovehub/services/registry/internal/app/services/workload/operations/creategrant/flows"
	"grovehub/services/registry/internal/app/services/workload/operations/creategrant/strategies"
	validator "grovehub/services/registry/internal/app/validators/workload"
	"time"
)

type GrantCreator struct {
	repository repository.GrantRepository
	validator  validator.Validator
}

var _ strategies.CreateGrantStrategy = (*GrantCreator)(nil)

func New(repository repository.GrantRepository, validator validator.Validator) strategies.CreateGrantStrategy {
	return &GrantCreator{repository: repository, validator: validator}
}
func (*GrantCreator) Authorize(ctx context.Context, _ *flows.CreateGrant) pipeline.Outcome[string] {
	if err := access.Require(ctx, capability.GrantCreate); err != nil {
		return pipeline.Fail[string](err)
	}
	return pipeline.Next[string]()
}
func (strategy *GrantCreator) Validate(_ context.Context, state *flows.CreateGrant) pipeline.Outcome[string] {
	request, err := coreannotation.Process(dto.GrantRequest{Params: dto.Params{WorkloadID: state.WorkloadID}, RequestBody: state.Input}, strategy.validator.GrantRules())
	if err != nil {
		return pipeline.Fail[string](err)
	}
	state.Input = request.RequestBody
	return pipeline.Next[string]()
}
func (*GrantCreator) Prepare(_ context.Context, state *flows.CreateGrant) pipeline.Outcome[string] {
	grantID, err := id.NewUUIDv7()
	if err != nil {
		return pipeline.Fail[string](helpers.RepositoryError(err))
	}
	state.Grant = entity.WorkloadGrant{GrantID: grantID, WorkloadID: state.WorkloadID, TargetProjectID: utils.OptionalString(state.Input.TargetProjectID), TargetTenantID: utils.OptionalString(state.Input.TargetTenantID), Scope: state.Input.Scope, Capability: state.Input.Capability, AllowDelegation: state.Input.AllowDelegation, CreatedAt: time.Now().UTC()}
	return pipeline.Next[string]()
}
func (strategy *GrantCreator) Persist(ctx context.Context, state *flows.CreateGrant) pipeline.Outcome[string] {
	if err := strategy.repository.Create(ctx, state.Grant); err != nil {
		return pipeline.Fail[string](helpers.RepositoryError(err))
	}
	return pipeline.Return(state.Grant.GrantID, false)
}
