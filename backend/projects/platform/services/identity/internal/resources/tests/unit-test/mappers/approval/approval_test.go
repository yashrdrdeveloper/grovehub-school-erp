package approval_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/entity"
	mapperimpl "grovehub/services/identity/internal/app/mappers/approval/impl"
)

func TestApprovalMapperKeepsDetailAllowlistAndCopiesIntent(t *testing.T) {
	payload := json.RawMessage(`{"name":"Project","members":["a"]}`)
	request := entity.ApprovalRequest{
		RequestID: "request-1", TenantID: "tenant-secret", PolicyID: "policy-1", RequesterID: "requester-1",
		RequestType: kind.PolicyChange, Payload: payload, PayloadSHA256: "hash-secret", Reason: "review",
		IdempotencyKey: "key-secret", Status: kind.Pending, CurrentStep: 1, StepCount: 2, Version: 3,
		ExpiresAt: time.Date(2026, 7, 8, 9, 10, 11, 0, time.UTC), CreatedAt: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 7, 2, 0, 0, 0, 0, time.UTC),
	}
	mapper := mapperimpl.New()
	detail := mapper.ToDetail(request)
	if detail.Summary.RequestID != request.RequestID || detail.PolicyID != request.PolicyID || detail.Reason != request.Reason || string(detail.Intent) != string(payload) {
		t.Fatalf("detail projection mismatch: %#v", detail)
	}
	detail.Intent[2] = 'x'
	if string(request.Payload) != `{"name":"Project","members":["a"]}` {
		t.Fatal("detail intent aliases the persisted payload")
	}

	encoded, err := json.Marshal(mapper.ToSummary(request))
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"tenant-secret", "hash-secret", "key-secret", "payload", "reason", "policy-1"} {
		if strings.Contains(string(encoded), secret) {
			t.Fatalf("summary disclosed %q: %s", secret, encoded)
		}
	}
	if mapper.ToDetail(request).Intent == nil {
		t.Fatal("non-empty intent unexpectedly became nil")
	}
}
