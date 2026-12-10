package creategrant

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/services/workload/operations/creategrant/flows"
	"grovehub/services/registry/internal/app/services/workload/operations/creategrant/strategies"
)

type CreateGrantOperation struct {
	strategy strategies.CreateGrantStrategy
}

func New(strategy strategies.CreateGrantStrategy) *CreateGrantOperation {
	return &CreateGrantOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *CreateGrantOperation) CreateGrant(ctx context.Context, workloadID string, input dto.GrantInput) (string, error) {
	flow := flows.CreateGrant{WorkloadID: workloadID, Input: input}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Authorize, operation.strategy.Validate, operation.strategy.Prepare, operation.strategy.Persist)
	return result, err
}
