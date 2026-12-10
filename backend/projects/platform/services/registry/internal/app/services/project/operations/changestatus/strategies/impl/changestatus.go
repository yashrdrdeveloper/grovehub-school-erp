package impl

import (
	"context"
	coreannotation "grovehub/libs/core/annotation"
	coredatabase "grovehub/libs/core/database"
	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	status "grovehub/services/registry/internal/app/constants/domain"
	definitions "grovehub/services/registry/internal/app/constants/error"
	dto "grovehub/services/registry/internal/app/dto/project"
	"grovehub/services/registry/internal/app/entity"
	projectrepo "grovehub/services/registry/internal/app/repository/project"
	tenantrepo "grovehub/services/registry/internal/app/repository/tenant"
	"grovehub/services/registry/internal/app/services/helpers"
	"grovehub/services/registry/internal/app/services/project/operations/changestatus/flows"
	"grovehub/services/registry/internal/app/services/project/operations/changestatus/strategies"
	validator "grovehub/services/registry/internal/app/validators/project"
)

type StatusChanger struct {
	projects  projectrepo.ProjectRepository
	tenants   tenantrepo.TenantRepository
	unit      coredatabase.UnitOfWork
	validator validator.Validator
}

var _ strategies.ChangeStatusStrategy = (*StatusChanger)(nil)

func New(projects projectrepo.ProjectRepository, tenants tenantrepo.TenantRepository, unit coredatabase.UnitOfWork, validator validator.Validator) strategies.ChangeStatusStrategy {
	return &StatusChanger{projects: projects, tenants: tenants, unit: unit, validator: validator}
}

func (strategy *StatusChanger) Validate(_ context.Context, state *flows.ChangeStatus) corepipeline.Outcome[entity.Project] {
	request, err := coreannotation.Process(dto.StatusRequest{Params: dto.Params{ProjectID: state.ProjectID}, RequestBody: state.Input}, strategy.validator.StatusRules())
	if err != nil {
		return corepipeline.Fail[entity.Project](err)
	}
	state.Input = request.RequestBody
	return corepipeline.Next[entity.Project]()
}

func (*StatusChanger) Authorize(ctx context.Context, state *flows.ChangeStatus) corepipeline.Outcome[entity.Project] {
	if _, err := scope.Require(ctx, scope.Target{Level: scope.Project, ProjectID: state.ProjectID}, capability.ProjectStatus); err != nil {
		return corepipeline.Fail[entity.Project](coreerrors.Wrap(definitions.Forbidden, err))
	}
	return corepipeline.Next[entity.Project]()
}

func (strategy *StatusChanger) Persist(ctx context.Context, state *flows.ChangeStatus) corepipeline.Outcome[entity.Project] {
	err := strategy.unit.Run(ctx, func(tx context.Context) error {
		result, err := strategy.projects.ChangeStatus(tx, state.ProjectID, state.Input.ExpectedVersion, state.Input.Status)
		if err != nil {
			return err
		}
		state.Result = result
		if state.Input.Status == status.Disabled {
			return strategy.tenants.InvalidateProjectSessions(tx, state.ProjectID)
		}
		return nil
	})
	if err != nil {
		return corepipeline.Fail[entity.Project](helpers.RepositoryError(err))
	}
	return corepipeline.Return(state.Result, false)
}
