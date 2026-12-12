// Package getbygid owns the Person GetByGID use case.
package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	personerrors "grovehub/services/foundation/internal/app/constants/error"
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
	if utils.IsNull(service) || utils.IsNull(service.validator) {
		return persondto.Person{}, coreerrors.NewError(personerrors.PersonReadFailed)
	}
	request, err := coreannotation.Process(request, service.validator.GetRules())
	if err != nil {
		return persondto.Person{}, err
	}
	if utils.IsNull(service.strategy) {
		return persondto.Person{}, coreerrors.NewError(personerrors.PersonReadFailed)
	}
	return service.strategy.Execute(ctx, request)
}
