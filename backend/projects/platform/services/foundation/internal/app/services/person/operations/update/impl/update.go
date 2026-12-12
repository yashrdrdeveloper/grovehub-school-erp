// Package update owns the Person Update use case.
package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	definitions "grovehub/services/foundation/internal/app/constants/error"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	updateflow "grovehub/services/foundation/internal/app/services/person/operations/update/flows"
	updatestrategies "grovehub/services/foundation/internal/app/services/person/operations/update/strategies"
)

type UpdateOperation struct {
	strategy updatestrategies.UpdateStrategy
}

func New(strategy updatestrategies.UpdateStrategy) *UpdateOperation {
	return &UpdateOperation{strategy: strategy}
}

// @ChainOfResponsibility
func (service *UpdateOperation) Update(ctx context.Context, request persondto.UpdatePersonRequest) (persondto.Person, error) {
	if utils.IsNull(service) || utils.IsNull(service.strategy) {
		return persondto.Person{}, coreerrors.NewError(definitions.PersonUpdateFailed)
	}
	result, _, err := corepipeline.RunService(ctx, &updateflow.Update{Request: request},
		service.strategy.Load,
		service.strategy.Apply,
		service.strategy.Persist,
	)
	return result, err
}
