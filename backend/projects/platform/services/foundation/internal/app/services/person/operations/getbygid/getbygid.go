// Package getbygid owns the Person GetByGID use case.
package getbygid

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	readstrategies "grovehub/services/foundation/internal/app/services/person/operations/getbygid/strategies"
	foundationvalidators "grovehub/services/foundation/internal/app/validators/person"
)

type GetByGIDOperation struct {
	strategy  readstrategies.GetByGIDStrategy
	validator foundationvalidators.PersonValidator
}

func New(strategy readstrategies.GetByGIDStrategy, validator foundationvalidators.PersonValidator) *GetByGIDOperation {
	return &GetByGIDOperation{strategy: strategy, validator: validator}
}

func (service *GetByGIDOperation) GetByGID(ctx context.Context, request persondto.GetPersonByGIDRequest) (persondto.Person, error) {
	request, err := coreannotation.Process(request, service.validator.GetRules())
	if err != nil {
		return persondto.Person{}, err
	}
	return service.strategy.Execute(ctx, request)
}
