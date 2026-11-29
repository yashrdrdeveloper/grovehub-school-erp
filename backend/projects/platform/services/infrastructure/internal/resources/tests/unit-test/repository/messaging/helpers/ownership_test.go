package helpers_test

import (
	"context"
	"errors"
	"testing"

	"grovehub/libs/platform/scope"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
	"grovehub/services/infrastructure/internal/app/repository/messaging/helpers"
)

func TestBindExecution(t *testing.T) {
	ctx := context.Background()
	for _, key := range []string{"project-id", "tenant-id", "scope-level"} {
		if _, err := helpers.BindExecution(ctx, dto.Event{Metadata: map[string]string{key: "forged"}}); !errors.Is(err, scope.ErrDenied) {
			t.Fatalf("unverified %s accepted: %v", key, err)
		}
	}
	if _, err := helpers.BindExecution(nil, dto.Event{}); !errors.Is(err, scope.ErrDenied) {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := helpers.BindExecution(cancelled, dto.Event{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := helpers.BindExecution(ctx, dto.Event{}); !errors.Is(err, scope.ErrDenied) {
		t.Fatal(err)
	}
	for _, target := range []scope.Target{
		{Level: scope.Platform},
		{Level: scope.Project, ProjectID: "project"},
		{Level: scope.Tenant, ProjectID: "project", TenantID: "tenant"},
	} {
		verified, err := scope.WithVerifiedExecution(ctx, scope.Execution{
			Target: target, Capability: "test.publish", PrincipalType: scope.Workload,
			PrincipalID: "workload", WorkloadID: "workload", CallerProjectID: "caller",
		})
		if err != nil {
			t.Fatal(err)
		}
		original := dto.Event{EventID: "event", Topic: "topic", Payload: []byte("data"), Metadata: map[string]string{"source": "test"}}
		bound, err := helpers.BindExecution(verified, original)
		if err != nil || bound.Metadata["project-id"] != target.ProjectID || bound.Metadata["tenant-id"] != target.TenantID || bound.Metadata["scope-level"] != string(target.Level) || bound.Metadata["source"] != "test" {
			t.Fatalf("incorrect scope: %+v, %v", bound.Metadata, err)
		}
		if len(original.Metadata) != 1 {
			t.Fatal("caller metadata mutated")
		}
		if _, err := helpers.BindExecution(verified, bound); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"project-id", "tenant-id", "scope-level", "Project-Id", "Tenant-ID", "Scope-Level", "Event-ID"} {
			if _, err := helpers.BindExecution(verified, dto.Event{Metadata: map[string]string{key: "forged"}}); !errors.Is(err, scope.ErrDenied) {
				t.Fatalf("mismatched %s accepted: %v", key, err)
			}
		}
	}
}
