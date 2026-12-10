package activity_storage_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"grovehub/services/audit/internal/app/entity"
	activityimpl "grovehub/services/audit/internal/app/mappers/activity/impl"
	storageimpl "grovehub/services/audit/internal/app/mappers/storage/impl"
	storageservice "grovehub/services/audit/internal/app/services/storage"
)

func TestActivityMapperPreservesAllowlistRawDataAndCollectionSemantics(t *testing.T) {
	occurredAt := time.Date(2026, 10, 11, 12, 13, 14, 123456789, time.UTC)
	actorID := "actor-1"
	value := entity.Activity{
		ProjectID: "private-project", TenantID: "private-tenant", AuditID: "audit-1", SourceEventID: "source-event-1",
		AssetType: "account", AssetID: "asset-1", AuditType: "change", Operation: "UPDATE", Source: "identity",
		ActorID: &actorID, AssetVersion: 8, Data: json.RawMessage(`{"changed":true}`), SemanticHash: "private-hash",
		OccurredAt: occurredAt, IngestedAt: occurredAt.Add(time.Second),
	}
	mapper := activityimpl.NewActivityMapper()
	response := mapper.ToResponse(value)
	if response.AuditID != value.AuditID || response.SourceEventID != value.SourceEventID || string(response.Data) != string(value.Data) || response.ActorID != value.ActorID || response.OccurredAt != value.OccurredAt || response.IngestedAt != value.IngestedAt {
		t.Fatalf("activity response mapping mismatch: %#v", response)
	}
	encoded, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	for _, private := range []string{"private-project", "private-tenant", "private-hash"} {
		if strings.Contains(string(encoded), private) {
			t.Fatalf("activity response disclosed %q: %s", private, encoded)
		}
	}
	if mapper.ToResponses(nil) != nil {
		t.Fatal("nil collection did not remain nil")
	}
	empty := mapper.ToResponses([]entity.Activity{})
	if empty == nil || len(empty) != 0 {
		t.Fatalf("empty collection semantics changed: %#v", empty)
	}
}

func TestStorageMapperPreservesAllPostgresStatistics(t *testing.T) {
	mapper := storageimpl.NewStorageMapper()
	input := storageservice.TableStats{Name: "audit_events", TableBytes: 101, IndexBytes: 202, TotalBytes: 303, EstimatedRows: 404, DeadRows: 5}
	got := mapper.ToResponse(input)
	if got.Name != input.Name || got.TableBytes != input.TableBytes || got.IndexBytes != input.IndexBytes || got.TotalBytes != input.TotalBytes || got.EstimatedRows != input.EstimatedRows || got.DeadRows != input.DeadRows {
		t.Fatalf("storage projection mismatch: %#v", got)
	}
	if mapper.ToResponses(nil) != nil {
		t.Fatal("nil storage collection did not remain nil")
	}
	empty := mapper.ToResponses([]storageservice.TableStats{})
	if empty == nil || len(empty) != 0 {
		t.Fatalf("empty storage collection semantics changed: %#v", empty)
	}
}
