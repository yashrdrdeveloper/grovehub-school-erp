package helpers_test

import (
	"testing"

	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/events/consumers/activity/helpers"
)

func TestMatchesDelivery(t *testing.T) {
	entry := entity.Activity{ProjectID: "project", TenantID: "tenant", SourceEventID: "event"}
	valid := func() map[string]string {
		return map[string]string{"scope-level": "TENANT", "project-id": "project", "tenant-id": "tenant", "event-id": "event"}
	}
	if !helpers.MatchesDelivery(entry, valid()) {
		t.Fatal("matching ownership rejected")
	}
	if helpers.MatchesDelivery(entity.Activity{}, valid()) || helpers.MatchesDelivery(entry, nil) {
		t.Fatal("missing ownership accepted")
	}
	for _, key := range []string{"scope-level", "project-id", "tenant-id", "event-id"} {
		metadata := valid()
		delete(metadata, key)
		if helpers.MatchesDelivery(entry, metadata) {
			t.Fatalf("missing %s accepted", key)
		}
		metadata = valid()
		metadata[key] = "other"
		if helpers.MatchesDelivery(entry, metadata) {
			t.Fatalf("mismatched %s accepted", key)
		}
	}
	for _, alias := range []string{"Scope-Level", "Project-ID", "Tenant-Id", "Event-Id"} {
		metadata := valid()
		metadata[alias] = "other"
		if helpers.MatchesDelivery(entry, metadata) {
			t.Fatalf("ambiguous %s accepted", alias)
		}
	}
}
