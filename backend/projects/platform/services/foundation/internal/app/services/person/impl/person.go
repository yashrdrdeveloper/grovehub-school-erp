// Package impl composes the Foundation Person operations into one service.
package impl

import (
	"context"
	"strings"

	coredatabase "grovehub/libs/core/database"
	coreerrors "grovehub/libs/core/errors"
	headercontext "grovehub/libs/core/headercontext"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	personerrors "grovehub/services/foundation/internal/app/constants/error"
	persondto "grovehub/services/foundation/internal/app/dto/person"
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
}

var _ foundationservices.PersonService = (*PersonService)(nil)

func (service *PersonService) Resolve(ctx context.Context, request persondto.ResolvePersonRequest) (persondto.Person, error) {
	input := request.RequestBody
	result, err := service.Search(ctx, persondto.SearchPersonsRequest{RequestBody: coresearch.Request{
		Filters:  []coresearch.Filter{{Field: "contacts.email", Operator: coresearch.OperatorEquals, Values: []string{input.Email}}},
		PageInfo: coresearch.PageRequest{Rows: 2},
	}})
	if err != nil {
		return persondto.Person{}, err
	}
	if len(result.Items) > 1 {
		return persondto.Person{}, coreerrors.NewError(personerrors.PersonContactConflict)
	}
	if len(result.Items) == 1 {
		for _, email := range result.Items[0].Contacts.Emails {
			if strings.EqualFold(email.Value, input.Email) {
				return result.Items[0], nil
			}
		}
		return persondto.Person{}, coreerrors.NewError(personerrors.PersonContactConflict)
	}

	contacts := persondto.Contacts{Emails: []persondto.ContactValue{{Value: input.Email, IsPrimary: true}}}
	if utils.IsNotEmpty(input.PhoneNumber) {
		contacts.Phones = []persondto.ContactValue{{Value: input.PhoneNumber, IsPrimary: true}}
	}
	person, _, err := service.Create(headercontext.WithoutIdempotencyKey(ctx), persondto.CreatePersonRequest{
		RequestBody: persondto.CreatePerson{PersonNames: input.Names, Contacts: contacts},
	})
	return person, err
}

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
	return &PersonService{
		CreateOperation:     createoperation.New(createimpl.NewCreateStrategy(personRepository, contactRepository, unitOfWork, mapper, publisher)),
		GetByGIDOperation:   getoperation.New(getimpl.New(personRepository, contactRepository, mapper), validator),
		UpdateOperation:     updateoperation.New(updateimpl.New(personRepository, contactRepository, unitOfWork, mapper, publisher)),
		SearchOperation:     searchoperation.New(searchimpl.New(personRepository, contactRepository, mapper, validator)),
		DeactivateOperation: deactivateoperation.New(deactivateimpl.New(personRepository, contactRepository, unitOfWork, mapper, publisher), validator),
	}
}
