package helpers_test

import (
	"context"
	"testing"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/integration/internal/app/services/connection/helpers"
)

func TestOAuthCallbackProjectGeneration(t *testing.T) {
	project := "project"
	for _, tc := range []struct {
		name, caller, owner, capability string
		issued                          *string
		generation                      int64
		active, allow                   bool
	}{
		{"valid", project, project, "integration.oauth.callback", &project, 7, true, true},
		{"foreign caller", "foreign", project, "integration.oauth.callback", &project, 7, true, false},
		{"tenant moved", project, "foreign", "integration.oauth.callback", &project, 7, true, false},
		{"unbound state", project, project, "integration.oauth.callback", nil, 7, true, false},
		{"wrong capability", project, project, "integration.get", &project, 7, true, false},
		{"disabled tenant", project, project, "integration.oauth.callback", &project, 7, false, false},
		{"stale generation", project, project, "integration.oauth.callback", &project, 6, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := helpers.WithTenantState(context.Background(), func(context.Context, string) (session.TenantState, error) {
				return session.TenantState{ProjectID: tc.owner, Generation: 7, Active: tc.active}, nil
			})
			ctx, err := scope.WithVerifiedExecution(ctx, scope.Execution{
				Target:     scope.Target{Level: scope.Project, ProjectID: project},
				Capability: tc.capability, CallerProjectID: tc.caller,
				PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload",
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := helpers.RequireOAuthCallbackGeneration(ctx, "tenant", tc.issued, tc.generation); (err == nil) != tc.allow {
				t.Fatalf("unexpected authorization: %v", err)
			}
		})
	}
}
