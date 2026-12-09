package projectactivity_test

import (
	"encoding/json"
	"testing"
	"time"

	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	mapperimpl "grovehub/services/audit/internal/app/mappers/projectactivity/impl"
)

func TestProjectActivityProjectionPreservesVerifiedScopeAndFlattenedResponse(t *testing.T) {
	occurredAt := time.Date(2026, 8, 9, 10, 11, 12, 123456789, time.FixedZone("offset", 5*60*60+30*60))
	correlationID := "correlation-1"
	input := dto.Input{EventID: "event-1", ActorID: "actor-1", ResourceID: "resource-1", Operation: "UPDATE", OccurredAt: occurredAt, CorrelationID: &correlationID}
	mapper := mapperimpl.NewProjectActivityMapper()
	entity := mapper.ToEntity("verified-project", "verified-workload", input)
	if entity.ProjectID != "verified-project" || entity.WorkloadID != "verified-workload" {
		t.Fatalf("verified scope changed: %#v", entity)
	}
	wantTime := occurredAt.UTC().Truncate(time.Microsecond)
	if !entity.OccurredAt.Equal(wantTime) || entity.OccurredAt.Nanosecond() != wantTime.Nanosecond() {
		t.Fatalf("timestamp precision changed: got %s, want %s", entity.OccurredAt, wantTime)
	}
	response := mapper.ToResponse(entity)
	if response.ProjectID != "verified-project" || response.WorkloadID != "verified-workload" || response.Input.EventID != input.EventID || response.Input.CorrelationID == nil || *response.Input.CorrelationID != correlationID {
		t.Fatalf("response projection mismatch: %#v", response)
	}
	encoded, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"eventId":"event-1","actorId":"actor-1","resourceId":"resource-1","operation":"UPDATE","occurredAt":"2026-08-09T04:41:12.123456Z","correlationId":"correlation-1","projectId":"verified-project","workloadId":"verified-workload"}`
	if string(encoded) != want {
		t.Fatalf("flattened response JSON mismatch:\n got: %s\nwant: %s", encoded, want)
	}
}
