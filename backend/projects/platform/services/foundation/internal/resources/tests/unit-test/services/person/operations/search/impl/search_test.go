package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/foundation/internal/app/dto/person"
	serviceimpl "grovehub/services/foundation/internal/app/services/person/operations/search/impl"
)

func TestSearchRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.SearchOperation{}
	if _, err := operation.Search(context.Background(), dto.SearchPersonsRequest{}); err == nil {
		t.Fatal("Search accepted a missing strategy")
	}
}
