// Package deactivate owns the Person Deactivate use case.
package deactivate

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	corepipeline "grovehub/libs/core/pipeline"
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
	request, err := coreannotation.Process(request, service.validator.DeactivateRules())
	if err != nil {
		return persondto.Person{}, err
	}
	result, _, err := corepipeline.RunService(ctx, &deactivateflow.Deactivate{Request: request},
		service.strategy.Load,
		service.strategy.Prepare,
		service.strategy.Persist,
	)
	return result, err
}
