package impl

import (
	coredatabase "grovehub/libs/core/database"
	eventproducers "grovehub/services/foundation/internal/app/events/producers/person"
	foundationmappers "grovehub/services/foundation/internal/app/mappers/person"
	contactrepository "grovehub/services/foundation/internal/app/repository/contact"
	personrepository "grovehub/services/foundation/internal/app/repository/person"
	updatestrategies "grovehub/services/foundation/internal/app/services/person/operations/update/strategies"
)

// @Strategy
type Updater struct {
	persons    personrepository.PersonRepository
	contacts   contactrepository.ContactRepository
	unitOfWork coredatabase.UnitOfWork
	mapper     foundationmappers.PersonMapper
	events     eventproducers.ChangedProducer
}

var _ updatestrategies.UpdateStrategy = (*Updater)(nil)

func New(persons personrepository.PersonRepository, contacts contactrepository.ContactRepository, unit coredatabase.UnitOfWork, mapper foundationmappers.PersonMapper, events eventproducers.ChangedProducer) updatestrategies.UpdateStrategy {
	return &Updater{persons: persons, contacts: contacts, unitOfWork: unit, mapper: mapper, events: events}
}
