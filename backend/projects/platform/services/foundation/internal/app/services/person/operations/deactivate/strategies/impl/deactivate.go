package impl

import (
	coredatabase "grovehub/libs/core/database"
	eventproducers "grovehub/services/foundation/internal/app/events/producers/person"
	foundationmappers "grovehub/services/foundation/internal/app/mappers/person"
	contactrepository "grovehub/services/foundation/internal/app/repository/contact"
	personrepository "grovehub/services/foundation/internal/app/repository/person"
	deactivatestrategies "grovehub/services/foundation/internal/app/services/person/operations/deactivate/strategies"
)

// @Strategy
type Deactivator struct {
	persons    personrepository.PersonRepository
	contacts   contactrepository.ContactRepository
	unitOfWork coredatabase.UnitOfWork
	mapper     foundationmappers.PersonMapper
	events     eventproducers.ChangedProducer
}

var _ deactivatestrategies.DeactivateStrategy = (*Deactivator)(nil)

func New(persons personrepository.PersonRepository, contacts contactrepository.ContactRepository, unit coredatabase.UnitOfWork, mapper foundationmappers.PersonMapper, events eventproducers.ChangedProducer) deactivatestrategies.DeactivateStrategy {
	return &Deactivator{persons: persons, contacts: contacts, unitOfWork: unit, mapper: mapper, events: events}
}
