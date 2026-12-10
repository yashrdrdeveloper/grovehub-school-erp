package helpers_test

import (
	"context"
	"errors"
	"testing"

	"grovehub/libs/platform/scope"
	"grovehub/services/infrastructure/client/messaging"
	dto "grovehub/services/infrastructure/internal/app/dto/messaging"
	"grovehub/services/infrastructure/internal/app/services/eventstore/helpers"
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

type sourceSink struct {
	event dto.Event
}

func (sink *sourceSink) Enqueue(ctx context.Context, event dto.Event) error {
	bound, err := helpers.BindExecution(ctx, event)
	sink.event = bound
	return err
}

func TestProducerSourceBinding(t *testing.T) {
	ctx, err := scope.WithVerifiedExecution(context.Background(), scope.Execution{
		Target:     scope.Target{Level: scope.Tenant, ProjectID: "project", TenantID: "tenant"},
		Capability: "test.publish", PrincipalType: scope.Workload,
		PrincipalID: "workload", WorkloadID: "workload",
	})
	if err != nil {
		t.Fatal(err)
	}
	key := messaging.ProducerSourceMetadata
	sink := &sourceSink{}
	store := messaging.BindEventSource(sink, "identity")
	event := dto.Event{EventID: "event", Topic: "topic", Payload: []byte("data")}
	if err := store.Enqueue(ctx, event); err != nil || sink.event.Metadata[key] != "identity" {
		t.Fatalf("configured producer source missing: %v", err)
	}
	for _, metadata := range []map[string]string{
		{key: "foundation"}, {"Producer-Source": "identity"},
	} {
		event.Metadata = metadata
		if err := store.Enqueue(ctx, event); !errors.Is(err, scope.ErrDenied) {
			t.Fatalf("forged source accepted: %v", err)
		}
	}
	event.Metadata = map[string]string{key: "identity"}
	if _, err := helpers.BindExecution(ctx, event); !errors.Is(err, scope.ErrDenied) {
		t.Fatalf("unbound provenance accepted: %v", err)
	}
}
