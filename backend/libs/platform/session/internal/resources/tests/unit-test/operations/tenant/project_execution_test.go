package tenant_test

import (
	"context"
	"errors"
	"testing"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
)

func TestProjectExecutionTenantGeneration(t *testing.T) {
	for _, tc := range []struct {
		name    string
		caller  string
		owner   string
		active  bool
		missing bool
		want    bool
	}{
		{"same project", "project-a", "project-a", true, false, true},
		{"foreign tenant", "project-a", "project-b", true, false, false},
		{"foreign caller", "project-b", "project-a", true, false, false},
		{"inactive tenant", "project-a", "project-a", false, false, false},
		{"missing lookup", "project-a", "project-a", true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Even a permissive tenant-only check cannot bypass a project grant.
			ctx := session.WithTenantCheck(context.Background(), func(context.Context, string) (int64, error) {
				return 3, nil
			})
			if !tc.missing {
				ctx = session.WithTenantStateLookup(ctx, func(context.Context, string) (session.TenantState, error) {
					return session.TenantState{ProjectID: tc.owner, Generation: 3, Active: tc.active}, nil
				})
			}
			ctx, err := scope.WithVerifiedExecution(ctx, scope.Execution{
				Target:     scope.Target{Level: scope.Project, ProjectID: "project-a"},
				Capability: "identity.auth.login", CallerProjectID: tc.caller,
				PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload",
			})
			if err != nil {
				t.Fatal(err)
			}
			generation, err := session.TenantGeneration(ctx, "tenant")
			if tc.want {
				if err != nil || generation != 3 || session.CheckTenantSession(ctx, "tenant", 3) != nil {
					t.Fatalf("valid project rejected: %d, %v", generation, err)
				}
				if err := session.CheckTenantSession(ctx, "tenant", 2); !errors.Is(err, session.ErrTenantDenied) {
					t.Fatal("stale generation accepted")
				}
			} else if generation != 0 || !errors.Is(err, session.ErrTenantDenied) {
				t.Fatalf("unauthorized tenant accepted: %d, %v", generation, err)
			}
		})
	}
}
