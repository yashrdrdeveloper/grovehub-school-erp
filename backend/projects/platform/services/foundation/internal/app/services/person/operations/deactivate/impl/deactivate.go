// Package deactivate owns the Person Deactivate use case.
package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	personerrors "grovehub/services/foundation/internal/app/constants/error"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	deactivateflow "grovehub/services/foundation/internal/app/services/person/operations/deactivate/flows"
	deactivatestrategies "grovehub/services/foundation/internal/app/services/person/operations/deactivate/strategies"
	foundationvalidators "grovehub/services/foundation/internal/app/validators/person"
)

type DeactivateOperation struct {
	strategy  deactivatestrategies.DeactivateStrategy
	validator foundationvalidators.PersonValidator
}

func New(strategy deactivatestrategies.DeactivateStrategy, validator foundationvalidators.PersonValidator) *DeactivateOperation {
	return &DeactivateOperation{strategy: strategy, validator: validator}
}

// @ChainOfResponsibility
func (service *DeactivateOperation) Deactivate(ctx context.Context, request persondto.DeactivatePersonRequest) (persondto.Person, error) {
	if utils.IsNull(service) || utils.IsNull(service.validator) {
		return persondto.Person{}, coreerrors.NewError(personerrors.PersonUpdateFailed)
	}
	request, err := coreannotation.Process(request, service.validator.DeactivateRules())
	if err != nil {
		return persondto.Person{}, err
	}
	if utils.IsNull(service.strategy) {
		return persondto.Person{}, coreerrors.NewError(personerrors.PersonUpdateFailed)
	}
	result, _, err := corepipeline.RunService(ctx, &deactivateflow.Deactivate{Request: request},
		service.strategy.Load,
		service.strategy.Prepare,
		service.strategy.Persist,
	)
	return result, err
}
