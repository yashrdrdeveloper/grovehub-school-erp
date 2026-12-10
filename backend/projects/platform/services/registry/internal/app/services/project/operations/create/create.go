package create

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/registry/internal/app/dto/project"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/services/project/operations/create/flows"
	"grovehub/services/registry/internal/app/services/project/operations/create/strategies"
)

type CreateOperation struct{ strategy strategies.CreateStrategy }

func New(strategy strategies.CreateStrategy) *CreateOperation {
	return &CreateOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *CreateOperation) Create(ctx context.Context, input dto.CreateInput) (entity.Project, error) {
	flow := flows.Create{Input: input}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Validate, operation.strategy.Authorize, operation.strategy.Prepare, operation.strategy.Persist)
	return result, err
}
