package helpers_test

import (
	"testing"

	"grovehub/services/audit/internal/app/constants/events"
	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/events/consumers/activity/helpers"
)

func TestMatchesDelivery(t *testing.T) {
	entry := entity.Activity{ProjectID: "project", TenantID: "tenant", SourceEventID: "event", Source: "identity", AuditType: "identity.account.changed.v1"}
	valid := func() map[string]string {
		return map[string]string{"scope-level": "TENANT", "project-id": "project", "tenant-id": "tenant", "event-id": "event", "event-type": entry.AuditType, "source": "identity", "producer-source": "identity"}
	}
	if !helpers.MatchesDelivery(entry, valid()) {
		t.Fatal("matching ownership rejected")
	}
	if helpers.MatchesDelivery(entity.Activity{}, valid()) || helpers.MatchesDelivery(entry, nil) {
		t.Fatal("missing ownership accepted")
	}
	for _, key := range []string{"scope-level", "project-id", "tenant-id", "event-id", "event-type", "source", "producer-source"} {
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
	for _, alias := range []string{"Scope-Level", "Project-ID", "Tenant-Id", "Event-Id", "Event-Type"} {
		metadata := valid()
		metadata[alias] = "other"
		if helpers.MatchesDelivery(entry, metadata) {
			t.Fatalf("ambiguous %s accepted", alias)
		}
	}
}

func TestOccurrenceDeliveryRequiresMatchingSource(t *testing.T) {
	entry := entity.Activity{
		ProjectID: "project", TenantID: "tenant", SourceEventID: "event",
		AuditType: events.ActivityOccurred, Source: "identity",
	}
	metadata := map[string]string{
		"scope-level": "TENANT", "project-id": "project",
		"tenant-id": "tenant", "event-id": "event", "event-type": entry.AuditType, "source": "identity", "producer-source": "identity",
	}
	if !helpers.MatchesDelivery(entry, metadata) {
		t.Fatal("matching occurrence source rejected")
	}
	metadata["source"] = "foundation"
	if helpers.MatchesDelivery(entry, metadata) {
		t.Fatal("foreign occurrence source accepted")
	}
	delete(metadata, "source")
	if helpers.MatchesDelivery(entry, metadata) {
		t.Fatal("missing occurrence source accepted")
	}
	metadata["source"] = "identity"
	delete(metadata, "producer-source")
	if helpers.MatchesDelivery(entry, metadata) {
		t.Fatal("missing bound producer source accepted")
	}
	metadata["producer-source"] = "integration"
	if helpers.MatchesDelivery(entry, metadata) {
		t.Fatal("foreign bound producer source accepted")
	}
	metadata["producer-source"] = "identity"
	metadata["Source"] = "identity"
	if helpers.MatchesDelivery(entry, metadata) {
		t.Fatal("ambiguous occurrence source accepted")
	}
}
