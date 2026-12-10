package register

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	dto "grovehub/services/registry/internal/app/dto/capability"
	"grovehub/services/registry/internal/app/services/capability/operations/register/flows"
	"grovehub/services/registry/internal/app/services/capability/operations/register/strategies"
)

type RegisterOperation struct{ strategy strategies.RegisterStrategy }

func New(strategy strategies.RegisterStrategy) *RegisterOperation {
	return &RegisterOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *RegisterOperation) Register(ctx context.Context, input dto.RegisterInput) (int, error) {
	flow := flows.Register{Input: input}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.ValidateRequest, operation.strategy.Authorize, operation.strategy.ValidateDefinitions, operation.strategy.Persist)
	return result, err
}
