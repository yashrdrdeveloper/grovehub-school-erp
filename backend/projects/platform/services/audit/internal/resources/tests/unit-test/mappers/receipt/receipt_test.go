package receipt_test

import (
	"encoding/json"
	"testing"
	"time"

	"grovehub/libs/platform/scope"
	dto "grovehub/services/audit/internal/app/dto/receipt"
	mapperimpl "grovehub/services/audit/internal/app/mappers/receipt/impl"
)

func TestReceiptMapperPreservesScopeVersionAndTimestampContract(t *testing.T) {
	occurredAt := time.Date(2026, 9, 10, 11, 12, 13, 987654321, time.FixedZone("offset", -4*60*60))
	correlationID := "correlation-2"
	target := scope.Target{ProjectID: "verified-project", TenantID: "verified-tenant"}
	input := dto.Input{ExecutionID: "execution-1", ResourceType: "account", ResourceID: "account-1", Operation: "UPDATE", PreviousVersion: 9223372036854775806, CorrelationID: &correlationID, OccurredAt: occurredAt}
	mapper := mapperimpl.NewReceiptMapper()
	entity := mapper.ToEntity(target, "verified-workload", input)
	if entity.ProjectID != target.ProjectID || entity.TenantID != target.TenantID || entity.WorkloadID != "verified-workload" {
		t.Fatalf("verified scope changed: %#v", entity)
	}
	if entity.PreviousVersion != input.PreviousVersion || !entity.OccurredAt.Equal(occurredAt.UTC().Truncate(time.Microsecond)) {
		t.Fatalf("persistence projection changed: %#v", entity)
	}
	response := mapper.ToResponse(entity)
	if response.PreviousVersion != "9223372036854775806" || response.CorrelationID == nil || *response.CorrelationID != correlationID {
		t.Fatalf("response conversion changed: %#v", response)
	}
	encoded, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"projectId":"verified-project","tenantId":"verified-tenant","workloadId":"verified-workload","executionId":"execution-1","resourceType":"account","resourceId":"account-1","operation":"UPDATE","previousVersion":"9223372036854775806","correlationId":"correlation-2","occurredAt":"2026-09-10T15:12:13.987654Z"}`
	if string(encoded) != want {
		t.Fatalf("receipt response JSON mismatch:\n got: %s\nwant: %s", encoded, want)
	}
}
