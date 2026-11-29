package session_test

import (
	"context"
	"errors"
	"testing"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
)

func TestScopedTenantSession(t *testing.T) {
	ctx := context.Background()
	target := scope.Target{Level: scope.Tenant, ProjectID: "project-a", TenantID: "tenant-a"}

	lookup := func(_ context.Context, projectID, tenantID string) (session.TenantState, error) {
		if projectID != target.ProjectID || tenantID != target.TenantID {
			return session.TenantState{}, errors.New("unknown target")
		}
		return session.TenantState{Generation: 3, Active: true}, nil
	}

	if err := session.CheckScopedTenantSession(ctx, lookup, target, 3); err != nil {
		t.Fatal(err)
	}
	for _, generation := range []int64{0, 2, 4} {
		if err := session.CheckScopedTenantSession(ctx, lookup, target, generation); !errors.Is(err, session.ErrTenantDenied) {
			t.Fatalf("invalid generation %d accepted: %v", generation, err)
		}
	}
	otherProject := target
	otherProject.ProjectID = "project-b"
	if err := session.CheckScopedTenantSession(ctx, lookup, otherProject, 3); !errors.Is(err, session.ErrTenantDenied) {
		t.Fatal("cross-project session accepted")
	}
	disabled := func(context.Context, string, string) (session.TenantState, error) {
		return session.TenantState{Generation: 3, Active: false}, nil
	}
	if state, err := session.LookupScopedTenant(ctx, disabled, target); err != nil || state.Active || state.Generation != 3 {
		t.Fatalf("disabled state must retain generation: %+v, %v", state, err)
	}
	if err := session.CheckScopedTenantSession(ctx, disabled, target, 3); !errors.Is(err, session.ErrTenantDenied) {
		t.Fatal("disabled session accepted")
	}
	if err := session.CheckScopedTenantSession(ctx, nil, target, 3); !errors.Is(err, session.ErrTenantDenied) {
		t.Fatal("missing lookup accepted")
	}
}

func TestBindProjectTenantState(t *testing.T) {
	var calls int
	lookup := func(_ context.Context, projectID, tenantID string) (session.TenantState, error) {
		calls++
		if projectID != "configured-project" || tenantID != "tenant-a" {
			t.Fatalf("unexpected lookup %s/%s", projectID, tenantID)
		}
		return session.TenantState{Generation: 5, Active: true}, nil
	}
	bound, err := session.BindProjectTenantState("configured-project", lookup)
	if err != nil {
		t.Fatal(err)
	}
	state, err := bound(context.Background(), "tenant-a")
	if err != nil || state.Generation != 5 || !state.Active || calls != 1 {
		t.Fatalf("unexpected state %+v, %v", state, err)
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, ctx := range []context.Context{nil, cancelled} {
		if _, err := bound(ctx, "tenant-a"); !errors.Is(err, session.ErrTenantDenied) {
			t.Fatal("invalid context accepted")
		}
	}
	if _, err := bound(context.Background(), ""); !errors.Is(err, session.ErrTenantDenied) || calls != 1 {
		t.Fatal("invalid tenant reached lookup")
	}
	if _, err := session.BindProjectTenantState("", lookup); !errors.Is(err, session.ErrTenantDenied) {
		t.Fatal("missing project accepted")
	}
	if _, err := session.BindProjectTenantState("project", nil); !errors.Is(err, session.ErrTenantDenied) {
		t.Fatal("missing lookup accepted")
	}
}

func TestLookupScopedTenantFailsClosed(t *testing.T) {
	ctx := context.Background()
	target := scope.Target{Level: scope.Tenant, ProjectID: "p", TenantID: "t"}
	for _, lookup := range []session.ProjectTenantStateLookup{
		func(context.Context, string, string) (session.TenantState, error) {
			return session.TenantState{Active: true}, nil
		},
		func(context.Context, string, string) (session.TenantState, error) {
			return session.TenantState{Generation: 1, Active: true}, errors.New("unavailable")
		},
	} {
		if _, err := session.LookupScopedTenant(ctx, lookup, target); !errors.Is(err, session.ErrTenantDenied) {
			t.Fatal("invalid state accepted")
		}
	}
	lookup := func(context.Context, string, string) (session.TenantState, error) {
		t.Fatal("non-tenant scope reached lookup")
		return session.TenantState{}, nil
	}
	for _, target := range []scope.Target{
		{Level: scope.Platform},
		{Level: scope.Project, ProjectID: "p"},
		{Level: scope.Tenant, TenantID: "t"},
	} {
		if _, err := session.LookupScopedTenant(ctx, lookup, target); !errors.Is(err, session.ErrTenantDenied) {
			t.Fatal("invalid scope accepted")
		}
	}
}
