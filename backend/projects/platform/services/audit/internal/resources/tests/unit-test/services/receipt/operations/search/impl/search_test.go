package impl_test

import (
	"context"
	"testing"

	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	serviceimpl "grovehub/services/audit/internal/app/services/receipt/operations/search/impl"
)

func TestSearchRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.SearchOperation{}
	if _, err := operation.Search(context.Background(), scope.Target{}, dto.SearchInput{}); err == nil {
		t.Fatal("Search accepted a missing strategy")
	}
}
