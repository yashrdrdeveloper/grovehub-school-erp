package create

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/registry/internal/app/dto/tenant"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/services/tenant/operations/create/flows"
	"grovehub/services/registry/internal/app/services/tenant/operations/create/strategies"
)

type CreateOperation struct{ strategy strategies.CreateStrategy }

func New(strategy strategies.CreateStrategy) *CreateOperation {
	return &CreateOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *CreateOperation) Create(ctx context.Context, projectID string, input dto.CreateInput) (entity.Tenant, error) {
	flow := flows.Create{ProjectID: projectID, Input: input}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Validate, operation.strategy.Authorize, operation.strategy.Prepare, operation.strategy.Persist)
	return result, err
}
