package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	serviceimpl "grovehub/services/audit/internal/app/services/projectactivity/operations/search/impl"
)

func TestSearchRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.SearchOperation{}
	if _, err := operation.Search(context.Background(), "project", dto.SearchInput{}); err == nil {
		t.Fatal("Search accepted a missing strategy")
	}
}
