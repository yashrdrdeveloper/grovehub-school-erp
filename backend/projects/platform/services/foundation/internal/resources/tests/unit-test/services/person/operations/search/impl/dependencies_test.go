package impl_test

import (
	"context"
	"testing"

	coresearch "grovehub/libs/core/search"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	"grovehub/services/foundation/internal/app/entity"
	personrepo "grovehub/services/foundation/internal/app/repository/person"
	searchimpl "grovehub/services/foundation/internal/app/services/person/operations/search/impl"
	searchcontracts "grovehub/services/foundation/internal/app/services/person/operations/search/strategies"
	searchstrategy "grovehub/services/foundation/internal/app/services/person/operations/search/strategies/impl"
	validatorimpl "grovehub/services/foundation/internal/app/validators/person/impl"
)

type emptySearchRepository struct{ personrepo.PersonRepository }

func (emptySearchRepository) Search(context.Context, coresearch.Query[string]) (coresearch.QueryResult[entity.Person], error) {
	return coresearch.QueryResult[entity.Person]{Items: []entity.Person{}}, nil
}

func TestSearchFailsClosedWhenCollaboratorsAreMissing(t *testing.T) {
	validator := validatorimpl.NewPersonValidator()
	for _, strategy := range []struct {
		name  string
		value searchcontracts.SearchStrategy
	}{
		{name: "validator", value: searchstrategy.New(nil, nil, nil, nil)},
		{name: "person repository", value: searchstrategy.New(nil, nil, nil, validator)},
		{name: "contact repository and mapper", value: searchstrategy.New(emptySearchRepository{}, nil, nil, validator)},
	} {
		t.Run(strategy.name, func(t *testing.T) {
			operation := searchimpl.New(strategy.value)
			if _, err := operation.Search(context.Background(), persondto.SearchPersonsRequest{}); err == nil {
				t.Fatal("Search did not fail closed for a missing collaborator")
			}
		})
	}
}
