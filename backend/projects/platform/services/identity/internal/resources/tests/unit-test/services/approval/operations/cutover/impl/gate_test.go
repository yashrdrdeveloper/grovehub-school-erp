package impl_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	cutoverimpl "grovehub/services/identity/internal/app/services/approval/operations/cutover/impl"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func TestRegistryExecutionGate(t *testing.T) {
	const project = "project-a"
	for _, tc := range []struct {
		name       string
		change     func(*session.Principal, *scope.Execution, *session.TenantState)
		configured bool
		recent     bool
	}{
		{"dynamic tenant", func(*session.Principal, *scope.Execution, *session.TenantState) {}, true, true},
		{"other project", func(_ *session.Principal, _ *scope.Execution, s *session.TenantState) { s.ProjectID = "other" }, false, false},
		{"disabled", func(_ *session.Principal, _ *scope.Execution, s *session.TenantState) { s.Active = false }, false, false},
		{"stale generation", func(_ *session.Principal, _ *scope.Execution, s *session.TenantState) { s.Generation++ }, false, false},
		{"wrong actor", func(_ *session.Principal, e *scope.Execution, _ *session.TenantState) { e.PrincipalID = "other" }, false, false},
		{"wrong session", func(_ *session.Principal, e *scope.Execution, _ *session.TenantState) { e.SessionID = "other" }, false, false},
		{"wrong tenant", func(_ *session.Principal, e *scope.Execution, _ *session.TenantState) { e.Target.TenantID = "other" }, false, false},
		{"foreign caller", func(_ *session.Principal, e *scope.Execution, _ *session.TenantState) { e.CallerProjectID = "other" }, false, false},
		{"stale authentication", func(a *session.Principal, _ *scope.Execution, _ *session.TenantState) {
			a.AuthenticatedAt = time.Now().Add(-time.Hour)
		}, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actor := session.Principal{
				ProjectID: project, TenantID: "tenant-b", AccountID: "actor", SessionID: "session",
				SessionGeneration: 2, AuthenticatedAt: time.Now().UTC(),
			}
			execution := scope.Execution{
				Target:     scope.Target{Level: scope.Tenant, ProjectID: project, TenantID: actor.TenantID},
				Capability: "identity.approvals.execute", CallerProjectID: project,
				PrincipalType: scope.User, PrincipalID: actor.AccountID, SessionID: actor.SessionID, WorkloadID: "workload",
			}
			state := session.TenantState{ProjectID: project, Active: true, Generation: 2}
			tc.change(&actor, &execution, &state)
			ctx, err := scope.WithVerifiedExecution(session.WithPrincipal(context.Background(), actor), execution)
			if err != nil {
				t.Fatal(err)
			}
			gate := cutoverimpl.New(func(_ context.Context, tenant string) (session.TenantState, error) {
				if tenant != actor.TenantID {
					t.Fatal("wrong tenant lookup")
				}
				return state, nil
			})
			if got := gate.Configured(ctx); got != tc.configured {
				t.Fatalf("configured = %v", got)
			}
			err = gate.Require(ctx)
			switch {
			case tc.recent && err != nil:
				t.Fatal(err)
			case !tc.configured && !errors.Is(err, authorization.ErrForbidden) && !errors.Is(err, principal.ErrTenantForbidden):
				t.Fatalf("expected forbidden: %v", err)
			case tc.configured && !tc.recent && !errors.Is(err, principal.ErrRecentAuthenticationRequired):
				t.Fatalf("expected recent authentication: %v", err)
			}
		})
	}
}

func TestUnscopedExecutionDenied(t *testing.T) {
	actor := session.Principal{ProjectID: "project-a", TenantID: "tenant-a", AccountID: "actor", SessionID: "session", SessionGeneration: 1}
	ctx := session.WithPrincipal(context.Background(), actor)
	gate := cutoverimpl.New(func(context.Context, string) (session.TenantState, error) {
		t.Fatal("unscoped request reached lookup")
		return session.TenantState{}, nil
	})
	if gate.Configured(ctx) || cutoverimpl.New(nil).Configured(ctx) || gate.Configured(context.Background()) {
		t.Fatal("unverified execution accepted")
	}
}
