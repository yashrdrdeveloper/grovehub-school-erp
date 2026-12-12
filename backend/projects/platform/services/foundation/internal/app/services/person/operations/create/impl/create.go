// Package create owns the Person Create service operation and its chain.
package impl

import (
	"context"

	coreerrors "grovehub/libs/core/errors"
	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	definitions "grovehub/services/foundation/internal/app/constants/error"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	personflow "grovehub/services/foundation/internal/app/services/person/operations/create/flows"
	createstrategies "grovehub/services/foundation/internal/app/services/person/operations/create/strategies"
)

// CreateOperation owns the Create-specific strategy dependency; embedding promotes
// Create to the parent PersonService without a forwarding wrapper.
type CreateOperation struct {
	creator createstrategies.CreateStrategy
}

func New(creator createstrategies.CreateStrategy) *CreateOperation {
	return &CreateOperation{creator: creator}
}

// @ChainOfResponsibility
func (service *CreateOperation) Create(ctx context.Context, request persondto.CreatePersonRequest) (persondto.Person, bool, error) {
	if utils.IsNull(service) || utils.IsNull(service.creator) {
		return persondto.Person{}, false, coreerrors.NewError(definitions.PersonCreateFailed)
	}
	flow := personflow.Create{Request: request}
	return corepipeline.RunService(ctx, &flow,
		service.creator.Prepare,
		service.creator.Idempotency,
		service.creator.Contacts,
		service.creator.Persist,
	)
}
