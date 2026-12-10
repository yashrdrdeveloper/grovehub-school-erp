// Package impl composes the Foundation Person operations into one service.
package impl

import (
	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	eventproducers "grovehub/services/foundation/internal/app/events/producers/person"
	foundationmappers "grovehub/services/foundation/internal/app/mappers/person"
	contactrepository "grovehub/services/foundation/internal/app/repository/contact"
	personrepository "grovehub/services/foundation/internal/app/repository/person"
	foundationservices "grovehub/services/foundation/internal/app/services/person"
	serviceconstants "grovehub/services/foundation/internal/app/services/person/constants"
	createoperation "grovehub/services/foundation/internal/app/services/person/operations/create"
	createimpl "grovehub/services/foundation/internal/app/services/person/operations/create/strategies/impl"
	deactivateoperation "grovehub/services/foundation/internal/app/services/person/operations/deactivate"
	deactivateimpl "grovehub/services/foundation/internal/app/services/person/operations/deactivate/strategies/impl"
	getoperation "grovehub/services/foundation/internal/app/services/person/operations/getbygid"
	getimpl "grovehub/services/foundation/internal/app/services/person/operations/getbygid/strategies/impl"
	resolveoperation "grovehub/services/foundation/internal/app/services/person/operations/resolve"
	resolveimpl "grovehub/services/foundation/internal/app/services/person/operations/resolve/strategies/impl"
	searchoperation "grovehub/services/foundation/internal/app/services/person/operations/search"
	searchimpl "grovehub/services/foundation/internal/app/services/person/operations/search/strategies/impl"
	updateoperation "grovehub/services/foundation/internal/app/services/person/operations/update"
	updateimpl "grovehub/services/foundation/internal/app/services/person/operations/update/strategies/impl"
	foundationvalidators "grovehub/services/foundation/internal/app/validators/person"
)

// @Service
type PersonService struct {
	*createoperation.CreateOperation
	*getoperation.GetByGIDOperation
	*updateoperation.UpdateOperation
	*searchoperation.SearchOperation
	*deactivateoperation.DeactivateOperation
	*resolveoperation.ResolveOperation
}

var _ foundationservices.PersonService = (*PersonService)(nil)

func NewPersonService(
	personRepository personrepository.PersonRepository,
	contactRepository contactrepository.ContactRepository,
	unitOfWork coredatabase.UnitOfWork,
	mapper foundationmappers.PersonMapper,
	validator foundationvalidators.PersonValidator,
	publisher eventproducers.ChangedProducer,
) foundationservices.PersonService {
	switch {
	case utils.IsNull(publisher):
		panic(serviceconstants.EventProducerRequired)
	case utils.IsNull(personRepository):
		panic(serviceconstants.PersonRepositoryRequired)
	case utils.IsNull(contactRepository):
		panic(serviceconstants.ContactRepositoryRequired)
	case utils.IsNull(unitOfWork):
		panic(serviceconstants.UnitOfWorkRequired)
	case utils.IsNull(mapper):
		panic(serviceconstants.MapperRequired)
	case utils.IsNull(validator):
		panic(serviceconstants.ValidatorRequired)
	}
	creator := createoperation.New(createimpl.NewCreateStrategy(personRepository, contactRepository, unitOfWork, mapper, publisher))
	searcher := searchoperation.New(searchimpl.New(personRepository, contactRepository, mapper, validator))
	return &PersonService{
		CreateOperation:     creator,
		GetByGIDOperation:   getoperation.New(getimpl.New(personRepository, contactRepository, mapper), validator),
		UpdateOperation:     updateoperation.New(updateimpl.New(personRepository, contactRepository, unitOfWork, mapper, publisher)),
		SearchOperation:     searcher,
		DeactivateOperation: deactivateoperation.New(deactivateimpl.New(personRepository, contactRepository, unitOfWork, mapper, publisher), validator),
		ResolveOperation:    resolveoperation.New(resolveimpl.New(searcher, creator)),
	}
}
