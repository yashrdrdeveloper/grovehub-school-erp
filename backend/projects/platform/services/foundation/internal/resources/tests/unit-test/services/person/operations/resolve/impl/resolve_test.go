package impl_test

import (
	"context"
	"testing"

	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/foundation/internal/app/dto/person"
	serviceimpl "grovehub/services/foundation/internal/app/services/person/operations/resolve/impl"
	strategyimpl "grovehub/services/foundation/internal/app/services/person/operations/resolve/strategies/impl"
)

type emptySearcher struct{}

func (emptySearcher) Search(context.Context, dto.SearchPersonsRequest) (coresearch.Result[dto.Person], error) {
	return coresearch.Result[dto.Person]{}, nil
}

func TestResolveRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.ResolveOperation{}
	if _, err := operation.Resolve(context.Background(), dto.ResolvePersonRequest{}); err == nil {
		t.Fatal("Resolve accepted a missing strategy")
	}
}

func TestResolveRejectsMissingStrategyDependencies(t *testing.T) {
	request := dto.ResolvePersonRequest{}
	if _, err := serviceimpl.New(strategyimpl.New(nil, nil)).Resolve(context.Background(), request); err == nil {
		t.Fatal("Resolve accepted a missing searcher")
	}
	if _, err := serviceimpl.New(strategyimpl.New(emptySearcher{}, nil)).Resolve(context.Background(), request); err == nil {
		t.Fatal("Resolve accepted a missing creator")
	}
}
