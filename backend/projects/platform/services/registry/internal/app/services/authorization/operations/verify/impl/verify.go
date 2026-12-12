package impl

import (
	"context"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	coreauthorization "grovehub/libs/platform/authorization"
	"grovehub/libs/platform/scope"
	verifyflow "grovehub/services/registry/internal/app/services/authorization/operations/verify/flows"
	"grovehub/services/registry/internal/app/services/authorization/operations/verify/strategies"
)

type VerifyOperation struct{ strategy strategies.VerifyStrategy }

func New(strategy strategies.VerifyStrategy) *VerifyOperation {
	return &VerifyOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *VerifyOperation) Verify(ctx context.Context, request coreauthorization.Request) (context.Context, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return nil, scope.ErrDenied
	}
	flow := verifyflow.Verify{Request: request}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Validate, operation.strategy.Resolve, operation.strategy.Verify, operation.strategy.Bind)
	return result, err
}
