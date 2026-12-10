package registerkey

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/services/workload/operations/registerkey/flows"
	"grovehub/services/registry/internal/app/services/workload/operations/registerkey/strategies"
)

type RegisterKeyOperation struct {
	strategy strategies.RegisterKeyStrategy
}

func New(strategy strategies.RegisterKeyStrategy) *RegisterKeyOperation {
	return &RegisterKeyOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *RegisterKeyOperation) RegisterKey(ctx context.Context, workloadID string, input dto.KeyInput) error {
	flow := flows.RegisterKey{WorkloadID: workloadID, Input: input}
	_, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Authorize, operation.strategy.Validate, operation.strategy.Decode, operation.strategy.Persist)
	return err
}
