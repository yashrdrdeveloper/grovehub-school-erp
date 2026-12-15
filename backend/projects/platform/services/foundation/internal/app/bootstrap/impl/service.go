package impl

import (
	personproducer "grovehub/services/foundation/internal/app/events/producers/person"
	mapperimpl "grovehub/services/foundation/internal/app/mappers/person/impl"
	"grovehub/services/foundation/internal/app/services/person"
	serviceimpl "grovehub/services/foundation/internal/app/services/person/impl"
	validator "grovehub/services/foundation/internal/app/validators/person"
	validatorimpl "grovehub/services/foundation/internal/app/validators/person/impl"
)

type services struct {
	person    person.PersonService
	validator validator.PersonValidator
}

func newServices(repositories repositories, producer personproducer.ChangedProducer) services {
	mapper := mapperimpl.NewPersonMapper()
	rules := validatorimpl.NewPersonValidator()

	return services{
		person: serviceimpl.NewPersonService(
			repositories.persons,
			repositories.contacts,
			repositories.unitOfWork,
			mapper,
			rules,
			producer,
		),
		validator: rules,
	}
}
