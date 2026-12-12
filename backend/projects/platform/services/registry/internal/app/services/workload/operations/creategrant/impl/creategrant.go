package impl

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	definitions "grovehub/services/registry/internal/app/constants/error"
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
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return "", coreerrors.NewError(definitions.Unavailable)
	}
	flow := flows.CreateGrant{WorkloadID: workloadID, Input: input}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Authorize, operation.strategy.Validate, operation.strategy.Prepare, operation.strategy.Persist)
	return result, err
}
