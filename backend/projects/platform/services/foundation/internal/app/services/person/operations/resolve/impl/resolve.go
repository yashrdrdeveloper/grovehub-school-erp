// Package resolve owns the Person Resolve use case.
package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	definitions "grovehub/services/foundation/internal/app/constants/error"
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
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return persondto.Person{}, coreerrors.NewError(definitions.PersonReadFailed)
	}
	flow := resolveflow.Resolve{Request: request}
	result, _, err := corepipeline.RunService(ctx, &flow, operation.strategy.Lookup, operation.strategy.Create)
	return result, err
}
