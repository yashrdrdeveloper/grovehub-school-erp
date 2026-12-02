package impl_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"grovehub/libs/platform/scope"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/account/impl"
	"grovehub/services/infrastructure/client/messaging"
)

type store struct {
	events []messaging.Event
}

func (s *store) Enqueue(_ context.Context, event messaging.Event) error {
	s.events = append(s.events, event)
	return nil
}

func TestScopedAccountEvents(t *testing.T) {
	const project = "11111111-1111-4111-8111-111111111111"
	tenant, other := "tenant-a", "tenant-b"
	outbox := &store{}
	p := impl.New(outbox)
	ctx := context.Background()
	account := &entity.Account{AccountID: "account", TenantID: &tenant}
	foreign := &entity.Account{AccountID: "account", TenantID: &other}
	global := &entity.Account{AccountID: "account"}
	bind := func(target scope.Target) context.Context {
		verified, err := scope.WithVerifiedExecution(ctx, scope.Execution{
			Target: target, Capability: "identity.account.test", PrincipalType: scope.System, PrincipalID: "test",
		})
		if err != nil {
			t.Fatal(err)
		}
		return verified
	}
	tenantCtx := bind(scope.Target{Level: scope.Tenant, ProjectID: project, TenantID: tenant})
	platformCtx := bind(scope.Target{Level: scope.Platform})
	projectCtx := bind(scope.Target{Level: scope.Project, ProjectID: project})
	for _, tc := range []struct {
		ctx       context.Context
		old, next *entity.Account
	}{
		{ctx, nil, account},
		{tenantCtx, foreign, account},
		{tenantCtx, nil, global},
		{platformCtx, nil, account},
		{projectCtx, nil, global},
		{tenantCtx, nil, nil},
	} {
		if err := p.Enqueue(tc.ctx, "UPDATED", tc.old, tc.next); !errors.Is(err, scope.ErrDenied) {
			t.Fatalf("invalid owner accepted: %v", err)
		}
	}
	if len(outbox.events) != 0 {
		t.Fatal("invalid events persisted")
	}
	if err := p.Enqueue(tenantCtx, "CREATED", nil, account); err != nil {
		t.Fatal(err)
	}
	event := outbox.events[0]
	var envelope struct {
		ProjectID string `json:"projectId"`
	}
	if err := json.Unmarshal(event.Payload, &envelope); err != nil || envelope.ProjectID != project || event.Metadata["project-id"] != project || event.Metadata["tenant-id"] != tenant {
		t.Fatalf("incorrect event ownership: %v, %+v", err, event.Metadata)
	}
	if err := p.Enqueue(platformCtx, "CREATED", nil, global); err != nil {
		t.Fatal(err)
	}
	if outbox.events[1].Metadata["scope-level"] != "PLATFORM" || outbox.events[1].Metadata["project-id"] != "" {
		t.Fatal("incorrect platform event ownership")
	}
}
