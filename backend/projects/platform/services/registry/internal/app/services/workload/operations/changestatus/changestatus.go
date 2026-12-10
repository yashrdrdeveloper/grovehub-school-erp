package changestatus

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/services/workload/operations/changestatus/flows"
	"grovehub/services/registry/internal/app/services/workload/operations/changestatus/strategies"
)

type ChangeStatusOperation struct {
	strategy strategies.ChangeStatusStrategy
}

func New(strategy strategies.ChangeStatusStrategy) *ChangeStatusOperation {
	return &ChangeStatusOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *ChangeStatusOperation) ChangeStatus(ctx context.Context, workloadID string, input dto.StatusInput) (entity.Workload, error) {
	flow := flows.ChangeStatus{WorkloadID: workloadID, Input: input}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Authorize, operation.strategy.Validate, operation.strategy.Persist)
	return result, err
}
