package impl

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	definitions "grovehub/services/registry/internal/app/constants/error"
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
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return 0, coreerrors.NewError(definitions.Unavailable)
	}
	flow := flows.Register{Input: input}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.ValidateRequest, operation.strategy.Authorize, operation.strategy.ValidateDefinitions, operation.strategy.Persist)
	return result, err
}
