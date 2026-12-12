package impl

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	definitions "grovehub/services/registry/internal/app/constants/error"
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
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return entity.Tenant{}, coreerrors.NewError(definitions.Unavailable)
	}
	flow := flows.Create{ProjectID: projectID, Input: input}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Validate, operation.strategy.Authorize, operation.strategy.Prepare, operation.strategy.Persist)
	return result, err
}
