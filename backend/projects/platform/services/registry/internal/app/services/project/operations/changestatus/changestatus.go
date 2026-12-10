package changestatus

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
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
	flow := flows.ChangeStatus{ProjectID: projectID, Input: input}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Validate, operation.strategy.Authorize, operation.strategy.Persist)
	return result, err
}
