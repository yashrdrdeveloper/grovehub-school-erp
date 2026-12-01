package impl

import (
	foundationmappers "grovehub/services/foundation/internal/app/mappers/person"
	contactrepository "grovehub/services/foundation/internal/app/repository/contact"
	personrepository "grovehub/services/foundation/internal/app/repository/person"
	searchstrategies "grovehub/services/foundation/internal/app/services/person/operations/search/strategies"
)

// @Strategy
type Searcher struct {
	persons  personrepository.PersonRepository
	contacts contactrepository.ContactRepository
	mapper   foundationmappers.PersonMapper
}

var _ searchstrategies.SearchStrategy = (*Searcher)(nil)

func New(persons personrepository.PersonRepository, contacts contactrepository.ContactRepository, mapper foundationmappers.PersonMapper) searchstrategies.SearchStrategy {
	return &Searcher{persons: persons, contacts: contacts, mapper: mapper}
}
