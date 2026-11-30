package impl_test

import (
	"context"
	"testing"

	coresearch "grovehub/libs/core/search"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/repository/activity"
	"grovehub/services/audit/internal/app/repository/activity/impl"
)

func TestRepositoryRejectsUnscopedOperations(t *testing.T) {
	r := impl.New(nil)
	for _, entry := range []entity.Activity{
		{ProjectID: "invalid", TenantID: "tenant"},
		{ProjectID: "11111111-1111-4111-8111-111111111111"},
	} {
		if err := r.Insert(context.Background(), entry); err != activity.ErrConflict {
			t.Fatalf("invalid insert scope accepted: %v", err)
		}
		if _, err := r.Search(context.Background(), entry.ProjectID, entry.TenantID, "", coresearch.Query[string]{}); err != coresearch.ErrInvalidQuery {
			t.Fatalf("invalid search scope accepted: %v", err)
		}
	}
}
