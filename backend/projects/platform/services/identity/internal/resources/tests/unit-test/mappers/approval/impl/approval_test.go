package impl_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/mappers/approval/impl"
)

func TestApprovalProjections(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	input := entity.ApprovalRequest{
		RequestID: "request", TenantID: "private-tenant", PolicyID: "policy", RequesterID: "requester",
		RequestType: kind.RoleAssignmentChange, Status: kind.Pending, CurrentStep: 1, StepCount: 2, Version: 3,
		Payload: json.RawMessage(`{"privateIntent":true}`), PayloadSHA256: "private-hash", IdempotencyKey: "private-key",
		Reason: "private-reason", CreatedAt: now, UpdatedAt: now.Add(time.Minute), ExpiresAt: now.Add(time.Hour),
	}
	mapper := impl.New()
	summary := mapper.ToSummary(input)
	if summary.RequestID != input.RequestID || summary.RequesterID != input.RequesterID || summary.RequestType != input.RequestType ||
		summary.Status != input.Status || summary.CurrentStep != input.CurrentStep || summary.StepCount != input.StepCount || summary.Version != input.Version ||
		!summary.CreatedAt.Equal(input.CreatedAt) || !summary.UpdatedAt.Equal(input.UpdatedAt) || !summary.ExpiresAt.Equal(input.ExpiresAt) {
		t.Fatalf("summary projection lost fields: %+v", summary)
	}
	encoded, err := json.Marshal(summary)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"private-tenant", "privateIntent", "private-hash", "private-key", "private-reason"} {
		if bytes.Contains(encoded, []byte(secret)) {
			t.Fatalf("summary disclosed %s", secret)
		}
	}
	detail := mapper.ToDetail(input)
	if detail.RequestID != summary.RequestID || detail.PolicyID != input.PolicyID || detail.Reason != input.Reason || !bytes.Equal(detail.Intent, input.Payload) {
		t.Fatalf("unexpected authorized detail: %+v", detail)
	}
	detail.Intent[0] = '['
	if input.Payload[0] != '{' {
		t.Fatal("detail shares mutable payload with entity")
	}
	snapshot := mapper.ToSnapshot(input)
	if snapshot.Status != input.Status || snapshot.Version != input.Version || snapshot.CurrentStep != input.CurrentStep ||
		snapshot.StepCount != input.StepCount || !snapshot.ExpiresAt.Equal(input.ExpiresAt) {
		t.Fatalf("unexpected event snapshot: %+v", snapshot)
	}
}
