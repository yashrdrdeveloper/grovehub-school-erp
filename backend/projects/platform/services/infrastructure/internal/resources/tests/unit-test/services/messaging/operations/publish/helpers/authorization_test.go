package helpers_test

import (
	"context"
	"errors"
	"testing"

	"grovehub/libs/platform/scope"
	"grovehub/services/infrastructure/internal/app/services/messaging/operations/publish/helpers"
)

func TestAuthorize(t *testing.T) {
	ctx := context.Background()
	target := scope.Target{Level: scope.Tenant, ProjectID: "p", TenantID: "t"}
	verified, err := scope.WithVerifiedExecution(ctx, scope.Execution{
		Target: target, Capability: "messaging.publish.mailbox_changed",
		PrincipalType: scope.Workload, PrincipalID: "worker", WorkloadID: "worker",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		ctx      context.Context
		topic    string
		metadata map[string]string
	}{
		{ctx, "mailbox_changed", nil},
		{verified, "other_topic", nil},
		{verified, "mailbox.*", nil},
		{verified, "mailbox_changed", map[string]string{"project-id": "foreign"}},
		{verified, "mailbox_changed", map[string]string{"tenant-id": "foreign"}},
	} {
		if _, err := helpers.Authorize(tc.ctx, tc.topic, []byte("payload"), tc.metadata); !errors.Is(err, scope.ErrDenied) {
			t.Fatalf("unexpected authorization: %v", err)
		}
	}
	event, err := helpers.Authorize(verified, "mailbox_changed", []byte("payload"), nil)
	if err != nil || event.EventID == "" || event.Metadata["event-id"] != event.EventID ||
		event.Metadata["project-id"] != "p" || event.Metadata["tenant-id"] != "t" {
		t.Fatalf("invalid scoped event: %+v, %v", event, err)
	}
}
