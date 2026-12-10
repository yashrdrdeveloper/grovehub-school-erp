package impl

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	definitions "grovehub/services/registry/internal/app/constants/error"
	dto "grovehub/services/registry/internal/app/dto/tenant"
	"grovehub/services/registry/internal/app/entity"
	repository "grovehub/services/registry/internal/app/repository/tenant"
	"grovehub/services/registry/internal/app/services/helpers"
	"grovehub/services/registry/internal/app/services/tenant/operations/changestatus/flows"
	"grovehub/services/registry/internal/app/services/tenant/operations/changestatus/strategies"
	validator "grovehub/services/registry/internal/app/validators/tenant"
)

type StatusChanger struct {
	repository repository.TenantRepository
	validator  validator.Validator
}

var _ strategies.ChangeStatusStrategy = (*StatusChanger)(nil)

func New(repository repository.TenantRepository, validator validator.Validator) strategies.ChangeStatusStrategy {
	return &StatusChanger{repository: repository, validator: validator}
}

func (strategy *StatusChanger) Validate(_ context.Context, state *flows.ChangeStatus) corepipeline.Outcome[entity.Tenant] {
	request := dto.StatusRequest{Params: dto.Params{ProjectID: state.ProjectID, TenantID: state.TenantID}, RequestBody: state.Input}
	validated, err := coreannotation.Process(request, strategy.validator.StatusRules())
	if err != nil {
		return corepipeline.Fail[entity.Tenant](err)
	}
	state.Input = validated.RequestBody
	return corepipeline.Next[entity.Tenant]()
}
func (*StatusChanger) Authorize(ctx context.Context, state *flows.ChangeStatus) corepipeline.Outcome[entity.Tenant] {
	if _, err := scope.Require(ctx, scope.Target{Level: scope.Tenant, ProjectID: state.ProjectID, TenantID: state.TenantID}, capability.TenantStatus); err != nil {
		return corepipeline.Fail[entity.Tenant](coreerrors.Wrap(definitions.Forbidden, err))
	}
	return corepipeline.Next[entity.Tenant]()
}
func (strategy *StatusChanger) Persist(ctx context.Context, state *flows.ChangeStatus) corepipeline.Outcome[entity.Tenant] {
	value, err := strategy.repository.ChangeStatus(ctx, state.ProjectID, state.TenantID, state.Input.ExpectedVersion, state.Input.Status)
	if err != nil {
		return corepipeline.Fail[entity.Tenant](helpers.RepositoryError(err))
	}
	return corepipeline.Return(value, false)
}
