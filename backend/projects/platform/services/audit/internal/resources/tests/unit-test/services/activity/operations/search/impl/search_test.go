package impl_test

import (
	"context"
	"testing"

	dto "grovehub/services/audit/internal/app/dto/activity"
	serviceimpl "grovehub/services/audit/internal/app/services/activity/operations/search/impl"
)

func TestSearchRejectsMissingStrategy(t *testing.T) {
	operation := &serviceimpl.SearchOperation{}
	if _, err := operation.Search(context.Background(), dto.Search{}); err == nil {
		t.Fatal("Search accepted a missing strategy")
	}
}
