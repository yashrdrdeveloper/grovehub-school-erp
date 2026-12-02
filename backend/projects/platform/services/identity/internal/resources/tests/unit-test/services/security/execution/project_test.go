package execution_test

import (
	"context"
	"testing"

	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/services/security/execution"
)

func TestProjectAuthenticationSideEffects(t *testing.T) {
	const project = "11111111-1111-4111-8111-111111111111"
	const foreign = "22222222-2222-4222-8222-222222222222"
	tenant := "tenant"
	for _, tc := range []struct {
		source string
		effect string
		owner  string
		want   bool
	}{
		{"identity.auth.login", "identity.authentication.audit", project, true},
		{"identity.auth.login", "identity.authentication.rejected-login", project, true},
		{"identity.auth.reset", "identity.authentication.audit", project, true},
		{"identity.auth.setup", "identity.account.setup", project, true},
		{"identity.auth.login", "identity.account.setup", project, false},
		{"identity.auth.forgot", "identity.authentication.audit", project, false},
		{"identity.auth.login", "identity.authentication.audit", foreign, false},
	} {
		ctx := session.WithTenantStateLookup(context.Background(), func(context.Context, string) (session.TenantState, error) {
			return session.TenantState{ProjectID: tc.owner, Generation: 1, Active: true}, nil
		})
		ctx, err := scope.WithVerifiedExecution(ctx, scope.Execution{
			Target:     scope.Target{Level: scope.Project, ProjectID: project},
			Capability: tc.source, CallerProjectID: project,
			PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload",
		})
		if err != nil {
			t.Fatal(err)
		}
		result, err := execution.AccountOperation(ctx, &tenant, tc.effect)
		if (err == nil) != tc.want {
			t.Fatalf("%s/%s: unexpected error %v", tc.source, tc.effect, err)
		}
		if tc.want {
			value, err := scope.Require(result, scope.Target{Level: scope.Tenant, ProjectID: project, TenantID: tenant}, tc.effect)
			if err != nil || value.PrincipalType != scope.System {
				t.Fatalf("incorrect internal execution: %+v, %v", value, err)
			}
		}
	}
}
