package impl

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	definitions "grovehub/services/registry/internal/app/constants/error"
	dto "grovehub/services/registry/internal/app/dto/project"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/services/project/operations/changestatus/flows"
	"grovehub/services/registry/internal/app/services/project/operations/changestatus/strategies"
)

type ChangeStatusOperation struct {
	strategy strategies.ChangeStatusStrategy
}

func New(strategy strategies.ChangeStatusStrategy) *ChangeStatusOperation {
	return &ChangeStatusOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *ChangeStatusOperation) ChangeStatus(ctx context.Context, projectID string, input dto.StatusInput) (entity.Project, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return entity.Project{}, coreerrors.NewError(definitions.Unavailable)
	}
	flow := flows.ChangeStatus{ProjectID: projectID, Input: input}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Validate, operation.strategy.Authorize, operation.strategy.Persist)
	return result, err
}
