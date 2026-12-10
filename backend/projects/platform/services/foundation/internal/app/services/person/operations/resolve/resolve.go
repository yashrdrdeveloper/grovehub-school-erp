// Package resolve owns the Person Resolve use case.
package resolve

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	resolveflow "grovehub/services/foundation/internal/app/services/person/operations/resolve/flows"
	strategies "grovehub/services/foundation/internal/app/services/person/operations/resolve/strategies"
)

type ResolveOperation struct{ strategy strategies.ResolveStrategy }

func New(strategy strategies.ResolveStrategy) *ResolveOperation {
	return &ResolveOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (operation *ResolveOperation) Resolve(ctx context.Context, request persondto.ResolvePersonRequest) (persondto.Person, error) {
	flow := resolveflow.Resolve{Request: request}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Lookup, operation.strategy.Create)
	return result, err
}
