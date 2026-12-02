package helpers_test

import (
	"context"
	"testing"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/services/authentication/helpers"
)

func TestCheckProjectAccount(t *testing.T) {
	tenant := "tenant"
	ctx := context.Background()
	if err := helpers.CheckProjectAccount(ctx, nil); err != nil {
		t.Fatal(err)
	}
	for _, owner := range []string{"project-a", "project-b"} {
		bound := session.WithTenantStateLookup(ctx, func(context.Context, string) (session.TenantState, error) {
			return session.TenantState{ProjectID: owner, Generation: 1, Active: true}, nil
		})
		bound, err := scope.WithVerifiedExecution(bound, scope.Execution{
			Target:     scope.Target{Level: scope.Project, ProjectID: "project-a"},
			Capability: "identity.auth.login", CallerProjectID: "project-a",
			PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload",
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := helpers.CheckProjectAccount(bound, &tenant); (err == nil) != (owner == "project-a") {
			t.Fatalf("unexpected ownership result: %v", err)
		}
		if err := helpers.CheckProjectAccount(bound, nil); err == nil {
			t.Fatal("unowned account accepted")
		}
	}
}
