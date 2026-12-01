package impl

import (
	foundationmappers "grovehub/services/foundation/internal/app/mappers/person"
	contactrepository "grovehub/services/foundation/internal/app/repository/contact"
	personrepository "grovehub/services/foundation/internal/app/repository/person"
	searchstrategies "grovehub/services/foundation/internal/app/services/person/operations/search/strategies"
	foundationvalidators "grovehub/services/foundation/internal/app/validators/person"
)

// @Strategy
type Searcher struct {
	persons   personrepository.PersonRepository
	contacts  contactrepository.ContactRepository
	mapper    foundationmappers.PersonMapper
	validator foundationvalidators.PersonValidator
}

var _ searchstrategies.SearchStrategy = (*Searcher)(nil)

func New(persons personrepository.PersonRepository, contacts contactrepository.ContactRepository, mapper foundationmappers.PersonMapper, validator foundationvalidators.PersonValidator) searchstrategies.SearchStrategy {
	return &Searcher{persons: persons, contacts: contacts, mapper: mapper, validator: validator}
}
