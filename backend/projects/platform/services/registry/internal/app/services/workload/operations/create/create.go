package create

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/services/workload/operations/create/flows"
	"grovehub/services/registry/internal/app/services/workload/operations/create/strategies"
)

type CreateOperation struct{ strategy strategies.CreateStrategy }

func New(strategy strategies.CreateStrategy) *CreateOperation {
	return &CreateOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *CreateOperation) Create(ctx context.Context, input dto.CreateInput) (entity.Workload, error) {
	flow := flows.Create{Input: input}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Authorize, operation.strategy.Validate, operation.strategy.Prepare, operation.strategy.Persist)
	return result, err
}
